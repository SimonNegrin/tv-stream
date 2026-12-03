package library

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type AudioTrack struct {
	Index    int    `json:"index"`
	Codec    string `json:"codec"`
	Channels int    `json:"channels,omitempty"`
	Language string `json:"language,omitempty"`
	Title    string `json:"title,omitempty"`
}

type SubtitleTrack struct {
	Index    int    `json:"index"`
	Source   string `json:"source"` // embedded | external
	Codec    string `json:"codec,omitempty"`
	Format   string `json:"format,omitempty"`
	Language string `json:"language,omitempty"`
	Title    string `json:"title,omitempty"`
	Path     string `json:"path,omitempty"`
}

type ProbeResult struct {
	DurationMS int64
	VideoCodec string
	Width      int
	Height     int
	Audio      []AudioTrack
	Subtitles  []SubtitleTrack
}

type Prober struct {
	Binary string
}

func NewProber() *Prober {
	return &Prober{Binary: "ffprobe"}
}

type ffprobeOutput struct {
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		Index     int    `json:"index"`
		CodecType string `json:"codec_type"`
		CodecName string `json:"codec_name"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		Channels  int    `json:"channels"`
		Tags      struct {
			Language string `json:"language"`
			Title    string `json:"title"`
		} `json:"tags"`
	} `json:"streams"`
}

func (p *Prober) Probe(ctx context.Context, path string) (*ProbeResult, error) {
	binary := p.Binary
	if binary == "" {
		binary = "ffprobe"
	}

	out, err := execCommand(ctx, binary,
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)
	if err != nil {
		return nil, err
	}

	var raw ffprobeOutput
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("parsear ffprobe: %w", err)
	}

	result := &ProbeResult{}
	if seconds, err := strconv.ParseFloat(raw.Format.Duration, 64); err == nil {
		result.DurationMS = int64(seconds * 1000)
	}

	for _, stream := range raw.Streams {
		switch stream.CodecType {
		case "video":
			if result.VideoCodec == "" {
				result.VideoCodec = stream.CodecName
				result.Width = stream.Width
				result.Height = stream.Height
			}
		case "audio":
			result.Audio = append(result.Audio, AudioTrack{
				Index:    stream.Index,
				Codec:    stream.CodecName,
				Channels: stream.Channels,
				Language: stream.Tags.Language,
				Title:    stream.Tags.Title,
			})
		case "subtitle":
			result.Subtitles = append(result.Subtitles, SubtitleTrack{
				Index:    stream.Index,
				Source:   "embedded",
				Codec:    stream.CodecName,
				Language: stream.Tags.Language,
				Title:    stream.Tags.Title,
			})
		}
	}
	return result, nil
}

var subtitleExtensions = map[string]bool{
	".srt": true, ".ass": true, ".ssa": true, ".vtt": true,
}

// ExternalSubtitles busca subtítulos sidecar junto al vídeo.
// Los índices empiezan en 1000 para no colisionar con los embebidos.
func ExternalSubtitles(videoPath string) []SubtitleTrack {
	dir := filepath.Dir(videoPath)
	stem := strings.TrimSuffix(filepath.Base(videoPath), filepath.Ext(videoPath))

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var tracks []SubtitleTrack
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !subtitleExtensions[ext] {
			continue
		}
		if !strings.HasPrefix(name, stem) {
			continue
		}
		rest := strings.TrimSuffix(strings.TrimPrefix(name, stem), filepath.Ext(name))
		if rest != "" && !strings.HasPrefix(rest, ".") && !strings.HasPrefix(rest, "-") && !strings.HasPrefix(rest, "_") {
			continue
		}
		language, ok := parseSubtitleRest(rest)
		if !ok {
			continue
		}
		tracks = append(tracks, SubtitleTrack{
			Source:   "external",
			Format:   strings.TrimPrefix(ext, "."),
			Language: language,
			Path:     filepath.Join(dir, name),
		})
	}

	sort.Slice(tracks, func(i, j int) bool {
		if tracks[i].Language == tracks[j].Language {
			return tracks[i].Path < tracks[j].Path
		}
		return tracks[i].Language < tracks[j].Language
	})
	for i := range tracks {
		tracks[i].Index = 1000 + i
	}
	return tracks
}

// parseSubtitleRest distingue "Pelicula.es.srt" de "Pelicula.trailer.srt".
func parseSubtitleRest(rest string) (string, bool) {
	t := strings.Trim(rest, ".-_ ")
	if t == "" {
		return "und", true
	}

	language := ""
	for _, part := range strings.Split(strings.ToLower(t), ".") {
		switch part {
		case "forced", "sdh", "cc", "commentary":
			continue
		}
		if base, _, found := strings.Cut(part, "-"); found {
			part = base
		}
		if len(part) < 2 || len(part) > 3 {
			return "", false
		}
		for _, r := range part {
			if r < 'a' || r > 'z' {
				return "", false
			}
		}
		language = part
	}
	if language == "" {
		language = "und"
	}
	return language, true
}

func execCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("%s: %s", name, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}
	return out, nil
}
