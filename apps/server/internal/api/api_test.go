package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"tvstream/internal/config"
	"tvstream/internal/library"
	"tvstream/internal/store"
)

func TestLibraryAndStream(t *testing.T) {
	root := t.TempDir()
	mediaDir := filepath.Join(root, "media")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		t.Fatal(err)
	}

	videoPath := filepath.Join(mediaDir, "Pleasantville (1998).mkv")
	content := []byte("0123456789abcdef")
	if err := os.WriteFile(videoPath, content, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := *config.Default()
	cfg.Server.DataDir = filepath.Join(root, "data")
	cfg.Library.Folders = []config.Folder{{Name: "Películas", Path: mediaDir, Kind: "movie"}}
	cfg.Library.VideoExtensions = []string{".mkv"}
	cfg.Auth.Enabled = false

	st, err := store.Open(filepath.Join(cfg.Server.DataDir, "tvstream.db"))
	if err != nil {
		t.Fatalf("abrir store: %v", err)
	}
	defer st.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	scanner := library.NewScanner(st, cfg.Library, logger)
	server := New(cfg, st, scanner, logger, "test", "server-test")

	// El escaneo falla en ffprobe (archivo falso), pero indexa igualmente.
	if _, err := scanner.Scan(context.Background()); err != nil {
		t.Fatalf("escanear: %v", err)
	}

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/v1/library/movies")
	if err != nil {
		t.Fatalf("listar películas: %v", err)
	}
	defer resp.Body.Close()

	var list struct {
		Items []mediaSummary `json:"items"`
		Total int            `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("decodificar lista: %v", err)
	}
	if list.Total != 1 || len(list.Items) != 1 {
		t.Fatalf("esperaba 1 película: %+v", list)
	}

	request, err := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/media/"+list.Items[0].ID+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Range", "bytes=0-3")

	stream, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("pedir stream: %v", err)
	}
	defer stream.Body.Close()

	if stream.StatusCode != http.StatusPartialContent {
		t.Fatalf("esperaba 206, obtenido %d", stream.StatusCode)
	}
	body, err := io.ReadAll(stream.Body)
	if err != nil {
		t.Fatalf("leer stream: %v", err)
	}
	if string(body) != "0123" {
		t.Fatalf("bytes inesperados: %q", string(body))
	}
	if got := stream.Header.Get("Content-Type"); got != "video/x-matroska" {
		t.Fatalf("content-type inesperado: %s", got)
	}
}
