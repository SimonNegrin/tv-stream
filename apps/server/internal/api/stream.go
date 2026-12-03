package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"tvstream/internal/library"
)

var videoContentTypes = map[string]string{
	".mkv":  "video/x-matroska",
	".mp4":  "video/mp4",
	".m4v":  "video/mp4",
	".webm": "video/webm",
	".avi":  "video/x-msvideo",
	".mov":  "video/quicktime",
	".ts":   "video/mp2t",
	".m2ts": "video/mp2t",
	".wmv":  "video/x-ms-wmv",
	".flv":  "video/x-flv",
}

func (s *Server) registerStream() {
	s.router.Get("/api/v1/media/{id}/stream", s.handleStream)
	s.router.Head("/api/v1/media/{id}/stream", s.handleStream)
	s.router.Get("/api/v1/media/{id}/subtitles/{index}", s.handleSubtitle)
	s.router.Get("/api/v1/images/{kind}/{file}", s.handleImage)
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	media, err := s.store.GetMedia(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "medio no encontrado")
		return
	}
	if media.MatchStatus == "missing" {
		writeJSONError(w, http.StatusGone, "gone", "el archivo ya no existe")
		return
	}

	file, err := os.Open(media.Path)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "archivo no accesible")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "no se pudo leer el archivo")
		return
	}

	w.Header().Set("Content-Type", contentTypeFor(media.Path))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, filepath.Base(media.Path), info.ModTime(), file)
}

func (s *Server) handleSubtitle(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(chi.URLParam(r, "index"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "índice inválido")
		return
	}

	media, err := s.store.GetMedia(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "medio no encontrado")
		return
	}

	var tracks []library.SubtitleTrack
	_ = json.Unmarshal([]byte(media.SubtitleTracksJSON), &tracks)

	var track *library.SubtitleTrack
	for i := range tracks {
		if tracks[i].Index == index && tracks[i].Source == "external" && tracks[i].Path != "" {
			track = &tracks[i]
			break
		}
	}
	if track == nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "subtítulo no encontrado")
		return
	}

	file, err := os.Open(track.Path)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "archivo de subtítulo no accesible")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "no se pudo leer el subtítulo")
		return
	}

	w.Header().Set("Content-Type", subtitleContentType(track.Format))
	w.Header().Set("Content-Disposition", "inline")
	http.ServeContent(w, r, filepath.Base(track.Path), info.ModTime(), file)
}

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	switch kind {
	case "poster", "backdrop", "still":
	default:
		writeJSONError(w, http.StatusNotFound, "not_found", "tipo de imagen no válido")
		return
	}

	base := filepath.Join(s.cfg.Server.DataDir, "cache", "images", kind)
	path := filepath.Join(base, chi.URLParam(r, "file"))
	if !strings.HasPrefix(path, base+string(os.PathSeparator)) {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "ruta inválida")
		return
	}

	file, err := os.Open(path)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", "imagen no encontrada")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "no se pudo leer la imagen")
		return
	}

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), file)
}

func contentTypeFor(path string) string {
	if contentType, ok := videoContentTypes[strings.ToLower(filepath.Ext(path))]; ok {
		return contentType
	}
	return "application/octet-stream"
}

func subtitleContentType(format string) string {
	switch strings.ToLower(format) {
	case "vtt":
		return "text/vtt; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}
