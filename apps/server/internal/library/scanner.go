package library

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tvstream/internal/config"
	"tvstream/internal/metadata"
	"tvstream/internal/store"
	"tvstream/internal/textutil"
)

type Scanner struct {
	store  *store.Store
	cfg    config.Library
	log    *slog.Logger
	prober *Prober
	meta   *metadata.Service
}

type Option func(*Scanner)

// WithMetadata conecta el enriquecido TMDB al escáner.
func WithMetadata(service *metadata.Service) Option {
	return func(s *Scanner) {
		if service != nil {
			s.meta = service
		}
	}
}

func NewScanner(st *store.Store, cfg config.Library, logger *slog.Logger, opts ...Option) *Scanner {
	scanner := &Scanner{store: st, cfg: cfg, log: logger, prober: NewProber()}
	for _, opt := range opts {
		opt(scanner)
	}
	return scanner
}

type Stats struct {
	Scanned int      `json:"scanned"`
	Added   int      `json:"added"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Missing int      `json:"missing"`
	Errors  []string `json:"errors,omitempty"`
}

func (st *Stats) addError(format string, args ...any) {
	if len(st.Errors) < 50 {
		st.Errors = append(st.Errors, fmt.Sprintf(format, args...))
	}
}

func (s *Scanner) Scan(ctx context.Context) (Stats, error) {
	return s.scan(ctx, false)
}

// ScanFull permite forzar el reprocesado de todos los archivos.
func (s *Scanner) ScanFull(ctx context.Context, full bool) (Stats, error) {
	return s.scan(ctx, full)
}

func (s *Scanner) scan(ctx context.Context, full bool) (Stats, error) {
	var stats Stats

	states, err := s.store.MediaStates()
	if err != nil {
		return stats, err
	}

	allowed := make(map[string]bool, len(s.cfg.VideoExtensions))
	for _, ext := range s.cfg.VideoExtensions {
		allowed[strings.ToLower(ext)] = true
	}
	minSize := s.cfg.MinSizeMB * 1024 * 1024
	seen := make(map[string]bool)

	for _, folder := range s.cfg.Folders {
		info, err := os.Stat(folder.Path)
		if err != nil {
			stats.addError("%s: %v", folder.Path, err)
			continue
		}
		if !info.IsDir() {
			stats.addError("%s: no es un directorio", folder.Path)
			continue
		}

		err = filepath.WalkDir(folder.Path, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				stats.addError("%s: %v", path, walkErr)
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}

			if d.IsDir() {
				if path != folder.Path && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") {
				return nil
			}

			fileInfo, err := os.Stat(path) // sigue enlaces simbólicos a archivos
			if err != nil {
				stats.addError("%s: %v", path, err)
				return nil
			}
			if !fileInfo.Mode().IsRegular() {
				return nil
			}
			if !allowed[strings.ToLower(filepath.Ext(path))] {
				return nil
			}
			if fileInfo.Size() < minSize {
				return nil
			}

			seen[path] = true
			stats.Scanned++

			if !full {
				if prev, ok := states[path]; ok &&
					prev.SizeBytes == fileInfo.Size() &&
					prev.Mtime == fileInfo.ModTime().Unix() &&
					!s.needsMetadata(prev) {
					stats.Skipped++
					return nil
				}
			}

			_, existed := states[path]
			if err := s.index(ctx, folder, path, fileInfo); err != nil {
				stats.addError("%s: %v", path, err)
				return nil
			}
			if existed {
				stats.Updated++
			} else {
				stats.Added++
			}
			return nil
		})
		if err != nil && ctx.Err() == nil {
			stats.addError("%s: %v", folder.Path, err)
		}
		if ctx.Err() != nil {
			return stats, ctx.Err()
		}
	}

	missing, err := s.store.MarkMissingExcept(seen)
	if err != nil {
		return stats, err
	}
	stats.Missing = missing
	return stats, nil
}

func (s *Scanner) needsMetadata(state store.MediaState) bool {
	if s.meta == nil || !s.meta.AutoMatch() || state.TMDBID != nil {
		return false
	}
	return state.MatchStatus == "auto" || state.MatchStatus == "review"
}

func (s *Scanner) index(ctx context.Context, folder config.Folder, path string, info os.FileInfo) error {
	rel, err := filepath.Rel(folder.Path, path)
	if err != nil {
		rel = filepath.Base(path)
	}

	parsed := Parse(rel, folder.Kind)
	media := store.NewMedia(folder.Kind, path)
	media.SizeBytes = info.Size()
	media.Mtime = info.ModTime().Unix()

	if folder.Kind == "series" {
		if parsed.Season == 0 || parsed.Episode == 0 {
			return fmt.Errorf("episodio sin temporada o número en %q", rel)
		}
		title := parsed.Title
		if title == "" {
			title = "Serie sin título"
		}
		seriesID, err := s.store.FindOrCreateSeriesForPath(title, yearPtr(parsed.Year), seriesPath(path))
		if err != nil {
			return err
		}
		media.Kind = "episode"
		media.SeriesID = &seriesID
		media.Season = intPtr(parsed.Season)
		media.Episode = intPtr(parsed.Episode)
		media.Title = parsed.EpisodeTitle
		if media.Title == "" {
			media.Title = fmt.Sprintf("Episodio %d", parsed.Episode)
		}
	} else {
		media.Kind = "movie"
		media.Title = parsed.Title
	}
	if media.Title == "" {
		media.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	media.SortTitle = textutil.SortTitle(media.Title)
	media.Year = yearPtr(parsed.Year)

	probeCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	probe, probeErr := s.prober.Probe(probeCtx, path)
	if probeErr != nil {
		if s.log != nil {
			s.log.Warn("ffprobe falló", "path", path, "err", probeErr)
		}
		media.MatchStatus = "review"
	}

	subs := ExternalSubtitles(path)
	if probe != nil {
		media.DurationMS = int64Ptr(probe.DurationMS)
		media.VideoCodec = probe.VideoCodec
		media.Width = intPtr(probe.Width)
		media.Height = intPtr(probe.Height)
		media.AudioTracksJSON = marshalJSON(probe.Audio)
		subs = append(probe.Subtitles, subs...)
	}
	media.SubtitleTracksJSON = marshalJSON(subs)

	if err := s.store.UpsertMedia(media); err != nil {
		return err
	}
	return s.enrich(ctx, path)
}

// enrich aplica TMDB después de indexar, para disponer ya del ID definitivo.
func (s *Scanner) enrich(ctx context.Context, path string) error {
	if s.meta == nil || !s.meta.Enabled() {
		return nil
	}
	stored, err := s.store.GetMediaByPath(path)
	if err != nil {
		return nil
	}
	if stored.Kind == "episode" {
		return s.meta.EnrichEpisode(ctx, stored)
	}
	return s.meta.EnrichMovie(ctx, stored)
}

func seriesPath(filePath string) string {
	dir := filepath.Dir(filePath)
	if isSeasonFolder(filepath.Base(dir)) {
		return filepath.Dir(dir)
	}
	return dir
}

func marshalJSON(value any) string {
	body, err := json.Marshal(value)
	if err != nil || len(body) == 0 {
		return "[]"
	}
	return string(body)
}

func yearPtr(year int) *int {
	if year <= 0 {
		return nil
	}
	return &year
}

func intPtr(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
}

func int64Ptr(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}
