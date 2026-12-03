package api

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"

	"tvstream/internal/library"
	"tvstream/internal/store"
)

type progressView struct {
	PositionMS int64  `json:"positionMs"`
	DurationMS int64  `json:"durationMs"`
	Watched    bool   `json:"watched"`
	UpdatedAt  string `json:"updatedAt"`
}

type mediaSummary struct {
	ID          string        `json:"id"`
	Kind        string        `json:"kind"`
	Title       string        `json:"title"`
	Year        *int          `json:"year,omitempty"`
	DurationMS  *int64        `json:"durationMs,omitempty"`
	PosterURL   string        `json:"posterUrl,omitempty"`
	BackdropURL string        `json:"backdropUrl,omitempty"`
	StillURL    string        `json:"stillUrl,omitempty"`
	MatchStatus string        `json:"matchStatus"`
	SeriesID    *string       `json:"seriesId,omitempty"`
	Season      *int          `json:"season,omitempty"`
	Episode     *int          `json:"episode,omitempty"`
	Progress    *progressView `json:"progress,omitempty"`
}

type videoInfo struct {
	Codec  string `json:"codec,omitempty"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

type subtitleView struct {
	Index    int    `json:"index"`
	Source   string `json:"source"`
	Codec    string `json:"codec,omitempty"`
	Format   string `json:"format,omitempty"`
	Language string `json:"language,omitempty"`
	Title    string `json:"title,omitempty"`
	URL      string `json:"url,omitempty"`
}

type mediaDetail struct {
	mediaSummary
	Overview  string               `json:"overview,omitempty"`
	Rating    *float64             `json:"rating,omitempty"`
	SizeBytes int64                `json:"sizeBytes"`
	Video     *videoInfo           `json:"video,omitempty"`
	Audio     []library.AudioTrack `json:"audio"`
	Subtitles []subtitleView       `json:"subtitles"`
	StreamURL string               `json:"streamUrl"`
}

type seriesSummary struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Year         *int     `json:"year,omitempty"`
	PosterURL    string   `json:"posterUrl,omitempty"`
	BackdropURL  string   `json:"backdropUrl,omitempty"`
	Rating       *float64 `json:"rating,omitempty"`
	MatchStatus  string   `json:"matchStatus"`
	EpisodeCount int      `json:"episodeCount"`
}

type seasonView struct {
	Number   int            `json:"number"`
	Episodes []mediaSummary `json:"episodes"`
}

type seriesDetail struct {
	seriesSummary
	Overview string       `json:"overview,omitempty"`
	Seasons  []seasonView `json:"seasons"`
}

func (s *Server) toMediaSummary(m *store.Media) mediaSummary {
	out := mediaSummary{
		ID:          m.ID,
		Kind:        m.Kind,
		Title:       m.Title,
		Year:        m.Year,
		DurationMS:  m.DurationMS,
		PosterURL:   imageURL("poster", m.PosterPath),
		BackdropURL: imageURL("backdrop", m.BackdropPath),
		StillURL:    imageURL("still", m.StillPath),
		MatchStatus: m.MatchStatus,
		SeriesID:    m.SeriesID,
		Season:      m.Season,
		Episode:     m.Episode,
	}
	if out.DurationMS == nil && m.RuntimeMS != nil {
		out.DurationMS = m.RuntimeMS
	}
	if m.Progress != nil {
		out.Progress = &progressView{
			PositionMS: m.Progress.PositionMS,
			DurationMS: m.Progress.DurationMS,
			Watched:    m.Progress.Watched,
			UpdatedAt:  m.Progress.UpdatedAt,
		}
	}
	return out
}

func (s *Server) toMediaDetail(m *store.Media) mediaDetail {
	out := mediaDetail{
		mediaSummary: s.toMediaSummary(m),
		Overview:     m.Overview,
		Rating:       m.Rating,
		SizeBytes:    m.SizeBytes,
		Audio:        parseAudio(m.AudioTracksJSON),
		Subtitles:    parseSubtitles(m.ID, m.SubtitleTracksJSON),
		StreamURL:    "/api/v1/media/" + m.ID + "/stream",
	}
	if m.VideoCodec != "" || m.Width != nil || m.Height != nil {
		video := &videoInfo{Codec: m.VideoCodec}
		if m.Width != nil {
			video.Width = *m.Width
		}
		if m.Height != nil {
			video.Height = *m.Height
		}
		out.Video = video
	}
	return out
}

func (s *Server) toSeriesSummary(series *store.Series) seriesSummary {
	return seriesSummary{
		ID:           series.ID,
		Title:        series.Title,
		Year:         series.Year,
		PosterURL:    imageURL("poster", series.PosterPath),
		BackdropURL:  imageURL("backdrop", series.BackdropPath),
		Rating:       series.Rating,
		MatchStatus:  series.MatchStatus,
		EpisodeCount: series.EpisodeCount,
	}
}

func (s *Server) toSeriesDetail(series *store.Series, episodes []*store.Media) seriesDetail {
	out := seriesDetail{
		seriesSummary: s.toSeriesSummary(series),
		Overview:      series.Overview,
		Seasons:       []seasonView{},
	}

	bySeason := make(map[int][]mediaSummary)
	for _, episode := range episodes {
		season := 0
		if episode.Season != nil {
			season = *episode.Season
		}
		bySeason[season] = append(bySeason[season], s.toMediaSummary(episode))
	}

	numbers := make([]int, 0, len(bySeason))
	for number := range bySeason {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	for _, number := range numbers {
		out.Seasons = append(out.Seasons, seasonView{
			Number:   number,
			Episodes: bySeason[number],
		})
	}
	return out
}

func imageURL(kind, path string) string {
	if path == "" {
		return ""
	}
	return "/api/v1/images/" + kind + "/" + filepath.Base(path)
}

func parseAudio(raw string) []library.AudioTrack {
	tracks := []library.AudioTrack{}
	_ = json.Unmarshal([]byte(raw), &tracks)
	return tracks
}

func parseSubtitles(mediaID, raw string) []subtitleView {
	var tracks []library.SubtitleTrack
	_ = json.Unmarshal([]byte(raw), &tracks)

	views := make([]subtitleView, 0, len(tracks))
	for _, track := range tracks {
		view := subtitleView{
			Index:    track.Index,
			Source:   track.Source,
			Codec:    track.Codec,
			Format:   track.Format,
			Language: track.Language,
			Title:    track.Title,
		}
		if track.Source == "external" && track.Path != "" {
			view.URL = fmt.Sprintf("/api/v1/media/%s/subtitles/%d", mediaID, track.Index)
		}
		views = append(views, view)
	}
	return views
}
