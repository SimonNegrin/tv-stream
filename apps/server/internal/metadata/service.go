package metadata

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"tvstream/internal/images"
	"tvstream/internal/store"
	"tvstream/internal/textutil"
	"tvstream/internal/tmdb"
)

// Service resuelve metadatos de TMDB y los persiste junto a las imágenes.
type Service struct {
	client    *tmdb.Client
	store     *store.Store
	images    *images.Store
	autoMatch bool
	log       *slog.Logger
	seriesMu  sync.Mutex
}

func NewService(client *tmdb.Client, st *store.Store, imageStore *images.Store, autoMatch bool, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		client:    client,
		store:     st,
		images:    imageStore,
		autoMatch: autoMatch,
		log:       logger,
	}
}

func (s *Service) Enabled() bool {
	return s != nil && s.client != nil && s.client.Enabled()
}

func (s *Service) AutoMatch() bool { return s != nil && s.autoMatch && s.Enabled() }

// EnrichMovie busca y aplica metadatos de una película. Los errores de TMDB no
// rompen el escaneo: se registran y se conservan los datos locales.
func (s *Service) EnrichMovie(ctx context.Context, media *store.Media) error {
	if !s.AutoMatch() || media == nil || media.Kind != "movie" || media.MatchStatus == "manual" {
		return nil
	}

	matchID := 0
	if media.TMDBID != nil {
		matchID = *media.TMDBID
	} else {
		year := 0
		if media.Year != nil {
			year = *media.Year
		}
		results, err := s.client.SearchMovie(ctx, media.Title, year)
		if err == nil && len(results) == 0 && year > 0 {
			results, err = s.client.SearchMovie(ctx, media.Title, 0)
		}
		if err != nil {
			s.log.Warn("búsqueda TMDB de película fallida", "title", media.Title, "err", err)
			return nil
		}
		decision := Decide(media.Title, year, movieCandidates(results))
		if decision.Status != StatusAuto {
			media.MatchStatus = StatusReview
			return s.store.UpdateMediaMetadata(media, false)
		}
		matchID = decision.Candidate.TMDBID
	}

	movie, err := s.client.Movie(ctx, matchID)
	if err != nil {
		s.log.Warn("detalle TMDB de película fallido", "tmdb_id", matchID, "err", err)
		return nil
	}
	s.applyMovie(media, movie)
	media.MatchStatus = StatusAuto

	if name, err := s.images.Ensure(ctx, images.KindPoster, media.ID, movie.PosterPath); err != nil {
		s.log.Warn("descargar póster fallido", "media_id", media.ID, "err", err)
	} else if name != "" {
		media.PosterPath = name
	}
	if name, err := s.images.Ensure(ctx, images.KindBackdrop, media.ID, movie.BackdropPath); err != nil {
		s.log.Warn("descargar fondo fallido", "media_id", media.ID, "err", err)
	} else if name != "" {
		media.BackdropPath = name
	}
	return s.store.UpdateMediaMetadata(media, false)
}

// EnrichEpisode resuelve la serie una sola vez y aplica los datos del episodio
// desde la temporada de TMDB. Un fallo de temporada no bloquea el escaneo.
func (s *Service) EnrichEpisode(ctx context.Context, media *store.Media) error {
	if !s.Enabled() || media == nil || media.Kind != "episode" || media.MatchStatus == "manual" {
		return nil
	}
	if media.SeriesID == nil || media.Season == nil {
		return nil
	}

	series, err := s.resolveSeries(ctx, *media.SeriesID)
	if err != nil || series == nil || series.TMDBID == nil {
		return nil
	}
	if series.MatchStatus != StatusAuto && series.MatchStatus != "manual" {
		return nil
	}

	season, err := s.client.Season(ctx, *series.TMDBID, *media.Season)
	if err != nil {
		s.log.Warn("temporada TMDB fallida", "series_id", series.ID, "season", *media.Season, "err", err)
		return nil
	}
	episode := findEpisode(season, media.Episode)
	if episode == nil {
		s.log.Debug("episodio no encontrado en TMDB", "series_id", series.ID, "season", *media.Season, "episode", media.Episode)
		return nil
	}
	s.applyEpisode(media, episode)
	media.MatchStatus = StatusAuto

	if name, err := s.images.Ensure(ctx, images.KindStill, media.ID, episode.StillPath); err != nil {
		s.log.Warn("descargar still fallido", "media_id", media.ID, "err", err)
	} else if name != "" {
		media.StillPath = name
	}
	return s.store.UpdateMediaMetadata(media, false)
}

// ApplyMovie aplica explícitamente un tmdbId elegido por el usuario.
func (s *Service) ApplyMovie(ctx context.Context, mediaID string, tmdbID int) (*store.Media, error) {
	if !s.Enabled() {
		return nil, tmdb.ErrDisabled
	}
	media, err := s.store.GetMedia(mediaID)
	if err != nil {
		return nil, err
	}
	if media.Kind != "movie" {
		return nil, errors.New("el medio no es una película")
	}

	movie, err := s.client.Movie(ctx, tmdbID)
	if err != nil {
		return nil, err
	}
	s.applyMovie(media, movie)
	media.MatchStatus = "manual"
	s.applyMovieImages(ctx, media, movie)
	if err := s.store.UpdateMediaMetadata(media, true); err != nil {
		return nil, err
	}
	return s.store.GetMedia(mediaID)
}

// ApplySeries aplica explícitamente un tmdbId a una serie y, sin bloquear el
// resultado, intenta enriquecer sus episodios.
func (s *Service) ApplySeries(ctx context.Context, seriesID string, tmdbID int) (*store.Series, error) {
	if !s.Enabled() {
		return nil, tmdb.ErrDisabled
	}
	series, err := s.store.GetSeriesByID(seriesID)
	if err != nil {
		return nil, err
	}

	show, err := s.client.TV(ctx, tmdbID)
	if err != nil {
		return nil, err
	}
	s.applySeries(series, show)
	series.MatchStatus = "manual"
	s.applySeriesImages(ctx, series, show)
	if err := s.store.UpdateSeriesMetadata(series, true); err != nil {
		return nil, err
	}

	episodes, err := s.store.EpisodesBySeries(seriesID)
	if err != nil {
		s.log.Warn("listar episodios para enriquecer", "series_id", seriesID, "err", err)
		return s.store.GetSeriesByID(seriesID)
	}
	cache := make(map[int]*tmdb.Season)
	for _, episode := range episodes {
		if episode.Season == nil || episode.MatchStatus == "manual" {
			continue
		}
		season, ok := cache[*episode.Season]
		if !ok {
			season, err = s.client.Season(ctx, tmdbID, *episode.Season)
			if err != nil {
				s.log.Warn("temporada TMDB fallida al corregir serie", "series_id", seriesID, "season", *episode.Season, "err", err)
				continue
			}
			cache[*episode.Season] = season
		}
		if item := findEpisode(season, episode.Episode); item != nil {
			s.applyEpisode(episode, item)
			episode.MatchStatus = StatusAuto
			if name, err := s.images.Ensure(ctx, images.KindStill, episode.ID, item.StillPath); err != nil {
				s.log.Warn("descargar still fallido", "media_id", episode.ID, "err", err)
			} else if name != "" {
				episode.StillPath = name
			}
			if err := s.store.UpdateMediaMetadata(episode, false); err != nil {
				s.log.Warn("guardar episodio enriquecido", "media_id", episode.ID, "err", err)
			}
		}
	}
	return s.store.GetSeriesByID(seriesID)
}

func (s *Service) resolveSeries(ctx context.Context, seriesID string) (*store.Series, error) {
	s.seriesMu.Lock()
	defer s.seriesMu.Unlock()

	series, err := s.store.GetSeriesByID(seriesID)
	if err != nil {
		return nil, err
	}
	if series.MatchStatus == "manual" || series.TMDBID != nil {
		return series, nil
	}
	if !s.AutoMatch() {
		return series, nil
	}

	year := 0
	if series.Year != nil {
		year = *series.Year
	}
	results, err := s.client.SearchTV(ctx, series.Title, year)
	if err == nil && len(results) == 0 && year > 0 {
		results, err = s.client.SearchTV(ctx, series.Title, 0)
	}
	if err != nil {
		s.log.Warn("búsqueda TMDB de serie fallida", "title", series.Title, "err", err)
		return series, nil
	}
	decision := Decide(series.Title, year, tvCandidates(results))
	if decision.Status != StatusAuto {
		series.MatchStatus = StatusReview
		if err := s.store.UpdateSeriesMetadata(series, false); err != nil {
			return series, err
		}
		return series, nil
	}

	show, err := s.client.TV(ctx, decision.Candidate.TMDBID)
	if err != nil {
		s.log.Warn("detalle TMDB de serie fallido", "tmdb_id", decision.Candidate.TMDBID, "err", err)
		return series, nil
	}
	s.applySeries(series, show)
	series.MatchStatus = StatusAuto
	s.applySeriesImages(ctx, series, show)
	if err := s.store.UpdateSeriesMetadata(series, false); err != nil {
		return series, err
	}
	return series, nil
}

func (s *Service) applyMovie(media *store.Media, movie *tmdb.Movie) {
	media.TMDBID = intPtr(movie.ID)
	if title := firstNonEmpty(movie.Title, movie.OriginalTitle); title != "" {
		media.Title = title
		media.SortTitle = textutil.SortTitle(title)
	}
	if year := yearFromDate(movie.ReleaseDate); year > 0 {
		media.Year = intPtr(year)
	}
	media.Overview = movie.Overview
	if movie.VoteAverage > 0 {
		rating := movie.VoteAverage
		media.Rating = &rating
	}
	if movie.Runtime > 0 {
		runtime := int64(movie.Runtime) * int64(time.Minute/time.Millisecond)
		media.RuntimeMS = &runtime
	}
}

func (s *Service) applySeries(series *store.Series, show *tmdb.TV) {
	series.TMDBID = intPtr(show.ID)
	if title := firstNonEmpty(show.Name, show.OriginalName); title != "" {
		series.Title = title
		series.SortTitle = textutil.SortTitle(title)
	}
	if year := yearFromDate(show.FirstAirDate); year > 0 {
		series.Year = intPtr(year)
	}
	series.Overview = show.Overview
	if show.VoteAverage > 0 {
		rating := show.VoteAverage
		series.Rating = &rating
	}
}

func (s *Service) applyEpisode(media *store.Media, episode *tmdb.SeasonEpisode) {
	media.TMDBID = intPtr(episode.ID)
	if episode.Name != "" {
		media.Title = episode.Name
		media.SortTitle = textutil.SortTitle(episode.Name)
	}
	if year := yearFromDate(episode.AirDate); year > 0 {
		media.Year = intPtr(year)
	}
	media.Overview = episode.Overview
	if episode.VoteAverage > 0 {
		rating := episode.VoteAverage
		media.Rating = &rating
	}
	if episode.Runtime > 0 {
		runtime := int64(episode.Runtime) * int64(time.Minute/time.Millisecond)
		media.RuntimeMS = &runtime
	}
}

func (s *Service) applyMovieImages(ctx context.Context, media *store.Media, movie *tmdb.Movie) {
	if name, err := s.images.Ensure(ctx, images.KindPoster, media.ID, movie.PosterPath); err != nil {
		s.log.Warn("descargar póster fallido", "media_id", media.ID, "err", err)
	} else if name != "" {
		media.PosterPath = name
	}
	if name, err := s.images.Ensure(ctx, images.KindBackdrop, media.ID, movie.BackdropPath); err != nil {
		s.log.Warn("descargar fondo fallido", "media_id", media.ID, "err", err)
	} else if name != "" {
		media.BackdropPath = name
	}
}

func (s *Service) applySeriesImages(ctx context.Context, series *store.Series, show *tmdb.TV) {
	if name, err := s.images.Ensure(ctx, images.KindPoster, series.ID, show.PosterPath); err != nil {
		s.log.Warn("descargar póster de serie fallido", "series_id", series.ID, "err", err)
	} else if name != "" {
		series.PosterPath = name
	}
	if name, err := s.images.Ensure(ctx, images.KindBackdrop, series.ID, show.BackdropPath); err != nil {
		s.log.Warn("descargar fondo de serie fallido", "series_id", series.ID, "err", err)
	} else if name != "" {
		series.BackdropPath = name
	}
}

func movieCandidates(results []tmdb.SearchMovieResult) []Candidate {
	candidates := make([]Candidate, 0, len(results))
	for _, result := range results {
		candidates = append(candidates, Candidate{
			TMDBID:        result.ID,
			Title:         result.Title,
			OriginalTitle: result.OriginalTitle,
			Year:          yearFromDate(result.ReleaseDate),
			Popularity:    result.Popularity,
		})
	}
	return candidates
}

func tvCandidates(results []tmdb.SearchTVResult) []Candidate {
	candidates := make([]Candidate, 0, len(results))
	for _, result := range results {
		candidates = append(candidates, Candidate{
			TMDBID:        result.ID,
			Title:         result.Name,
			OriginalTitle: result.OriginalName,
			Year:          yearFromDate(result.FirstAirDate),
			Popularity:    result.Popularity,
		})
	}
	return candidates
}

func findEpisode(season *tmdb.Season, number *int) *tmdb.SeasonEpisode {
	if season == nil || number == nil {
		return nil
	}
	for index := range season.Episodes {
		if season.Episodes[index].EpisodeNumber == *number {
			return &season.Episodes[index]
		}
	}
	return nil
}

func yearFromDate(value string) int {
	if len(value) < 4 {
		return 0
	}
	year := 0
	for _, r := range value[:4] {
		if r < '0' || r > '9' {
			return 0
		}
		year = year*10 + int(r-'0')
	}
	return year
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func intPtr(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
}
