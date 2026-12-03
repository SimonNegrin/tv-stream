package metadata

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"tvstream/internal/images"
	"tvstream/internal/store"
	"tvstream/internal/tmdb"
)

func serviceLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func readTMDBFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "tmdb", "testdata", name))
	if err != nil {
		t.Fatalf("leer fixture %s: %v", name, err)
	}
	return body
}

func imageFixture(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 120, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 120; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type serviceFixture struct {
	service   *Service
	store     *store.Store
	imageRoot string
	mu        sync.Mutex
	requests  map[string]int
}

func newServiceFixture(t *testing.T, autoMatch bool) *serviceFixture {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "tvstream.db"))
	if err != nil {
		t.Fatalf("abrir store: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	fixture := &serviceFixture{
		store:     st,
		imageRoot: t.TempDir(),
		requests:  make(map[string]int),
	}

	tmdbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.mu.Lock()
		fixture.requests[r.URL.Path]++
		fixture.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/search/movie":
			_, _ = w.Write(readTMDBFixture(t, "search_movie.json"))
		case "/movie/2657":
			_, _ = w.Write(readTMDBFixture(t, "movie.json"))
		case "/search/tv":
			_, _ = w.Write(readTMDBFixture(t, "search_tv.json"))
		case "/tv/1396":
			_, _ = w.Write(readTMDBFixture(t, "tv.json"))
		case "/tv/1396/season/1":
			_, _ = w.Write(readTMDBFixture(t, "season.json"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(tmdbServer.Close)

	pngBytes := imageFixture(t)
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	t.Cleanup(imageServer.Close)

	logger := serviceLogger()
	client := tmdb.New("test-key", "es-ES",
		tmdb.WithBaseURL(tmdbServer.URL),
		tmdb.WithCache(st),
		tmdb.WithLogger(logger),
		tmdb.WithRetries(1),
		tmdb.WithRateLimit(0),
	)
	imageStore := images.NewStore(fixture.imageRoot,
		images.WithBaseURL(imageServer.URL),
		images.WithLogger(logger),
	)
	fixture.service = NewService(client, st, imageStore, autoMatch, logger)
	return fixture
}

func (f *serviceFixture) count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests[path]
}

func upsertMovie(t *testing.T, st *store.Store, title string, year int) *store.Media {
	t.Helper()
	media := store.NewMedia("movie", "/media/"+title+".mkv")
	media.Title = title
	media.SortTitle = title
	media.Year = &year
	media.SizeBytes = 10
	media.Mtime = 1
	if err := st.UpsertMedia(media); err != nil {
		t.Fatalf("insertar película: %v", err)
	}
	stored, err := st.GetMediaByPath(media.Path)
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

func TestEnrichMovieDownloadsMetadataAndImages(t *testing.T) {
	fixture := newServiceFixture(t, true)
	media := upsertMovie(t, fixture.store, "Pleasantville", 1998)

	if err := fixture.service.EnrichMovie(context.Background(), media); err != nil {
		t.Fatalf("enriquecer película: %v", err)
	}
	stored, err := fixture.store.GetMedia(media.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.MatchStatus != StatusAuto || stored.TMDBID == nil || *stored.TMDBID != 2657 {
		t.Fatalf("match inesperado: %+v", stored)
	}
	if stored.Overview == "" || stored.Rating == nil || stored.RuntimeMS == nil {
		t.Fatalf("metadatos incompletos: %+v", stored)
	}
	if stored.PosterPath == "" || stored.BackdropPath == "" {
		t.Fatalf("faltan imágenes: %+v", stored)
	}
	for kind, name := range map[string]string{"poster": stored.PosterPath, "backdrop": stored.BackdropPath} {
		if _, err := os.Stat(filepath.Join(fixture.imageRoot, kind, name)); err != nil {
			t.Fatalf("imagen %s no escrita: %v", kind, err)
		}
	}
}

func TestEnrichMovieRespectsManualMetadata(t *testing.T) {
	fixture := newServiceFixture(t, true)
	media := upsertMovie(t, fixture.store, "Pleasantville", 1998)
	corrected := "Mi título corregido"
	if err := fixture.store.PatchMedia(media.ID, &corrected, nil, nil); err != nil {
		t.Fatal(err)
	}
	stored, _ := fixture.store.GetMedia(media.ID)

	if err := fixture.service.EnrichMovie(context.Background(), stored); err != nil {
		t.Fatalf("enriquecer manual: %v", err)
	}
	after, _ := fixture.store.GetMedia(media.ID)
	if after.Title != corrected || after.MatchStatus != "manual" {
		t.Fatalf("se sobrescribió un medio manual: %+v", after)
	}
	if fixture.count("/search/movie") != 0 {
		t.Fatal("no debería buscar en TMDB un medio manual")
	}
}

func TestEnrichSeriesOnceAndEpisodes(t *testing.T) {
	fixture := newServiceFixture(t, true)

	year := 2008
	seriesID, err := fixture.store.FindOrCreateSeriesForPath("Breaking Bad", &year, "/series/Breaking Bad")
	if err != nil {
		t.Fatal(err)
	}
	season := 1
	for number := 1; number <= 2; number++ {
		episode := store.NewMedia("episode", filepath.Join("/series/Breaking Bad", "S01E0"+string(rune('0'+number))+".mkv"))
		episode.SeriesID = &seriesID
		episode.Season = &season
		episode.Episode = &number
		episode.Title = "Episodio"
		episode.SizeBytes = 10
		episode.Mtime = 1
		if err := fixture.store.UpsertMedia(episode); err != nil {
			t.Fatal(err)
		}
		stored, err := fixture.store.GetMediaByPath(episode.Path)
		if err != nil {
			t.Fatal(err)
		}
		if err := fixture.service.EnrichEpisode(context.Background(), stored); err != nil {
			t.Fatalf("enriquecer episodio %d: %v", number, err)
		}
	}

	if got := fixture.count("/search/tv"); got != 1 {
		t.Fatalf("la serie debería resolverse una vez, búsquedas=%d", got)
	}
	if got := fixture.count("/tv/1396/season/1"); got != 1 {
		t.Fatalf("la temporada debería cachearse, peticiones=%d", got)
	}

	series, episodes, err := fixture.store.GetSeries(seriesID)
	if err != nil {
		t.Fatal(err)
	}
	if series.MatchStatus != StatusAuto || series.TMDBID == nil || *series.TMDBID != 1396 {
		t.Fatalf("serie inesperada: %+v", series)
	}
	if len(episodes) != 2 {
		t.Fatalf("episodios inesperados: %d", len(episodes))
	}
	if episodes[0].Title != "Piloto" || episodes[1].Title != "El gato está en la bolsa" {
		t.Fatalf("títulos de episodio no enriquecidos: %+v %+v", episodes[0].Title, episodes[1].Title)
	}
	if episodes[0].StillPath == "" || episodes[1].StillPath == "" {
		t.Fatalf("faltan stills: %+v", episodes)
	}
}

func TestApplySeriesUpdatesSeriesAndEpisodes(t *testing.T) {
	fixture := newServiceFixture(t, false)
	seriesID, err := fixture.store.FindOrCreateSeriesForPath("Demo Show", nil, "/series/Demo Show")
	if err != nil {
		t.Fatal(err)
	}
	season := 1
	for number := 1; number <= 2; number++ {
		episode := store.NewMedia("episode", filepath.Join("/series/Demo Show", "S01E0"+string(rune('0'+number))+".mkv"))
		episode.SeriesID = &seriesID
		episode.Season = &season
		episode.Episode = &number
		episode.Title = "Episodio"
		episode.SizeBytes = 10
		episode.Mtime = 1
		if err := fixture.store.UpsertMedia(episode); err != nil {
			t.Fatal(err)
		}
	}

	series, err := fixture.service.ApplySeries(context.Background(), seriesID, 1396)
	if err != nil {
		t.Fatalf("aplicar tmdbId a serie: %v", err)
	}
	if series.MatchStatus != "manual" || series.Title != "Breaking Bad" || series.TMDBID == nil {
		t.Fatalf("serie inesperada: %+v", series)
	}

	_, episodes, err := fixture.store.GetSeries(seriesID)
	if err != nil {
		t.Fatal(err)
	}
	if episodes[0].Title != "Piloto" || episodes[1].Title != "El gato está en la bolsa" {
		t.Fatalf("episodios no actualizados: %+v", episodes)
	}
	if episodes[0].StillPath == "" || episodes[1].StillPath == "" {
		t.Fatalf("faltan stills en episodios: %+v", episodes)
	}
}

func TestApplyMovieWorksWithoutAutoMatch(t *testing.T) {
	fixture := newServiceFixture(t, false)
	media := upsertMovie(t, fixture.store, "Pleasantville", 1998)

	updated, err := fixture.service.ApplyMovie(context.Background(), media.ID, 2657)
	if err != nil {
		t.Fatalf("aplicar tmdbId: %v", err)
	}
	if updated.MatchStatus != "manual" || updated.TMDBID == nil || *updated.TMDBID != 2657 {
		t.Fatalf("match manual inesperado: %+v", updated)
	}
	if updated.PosterPath == "" {
		t.Fatal("faltó el póster")
	}
}
