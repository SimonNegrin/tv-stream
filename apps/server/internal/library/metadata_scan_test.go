package library

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"tvstream/internal/config"
	"tvstream/internal/images"
	"tvstream/internal/metadata"
	"tvstream/internal/store"
	"tvstream/internal/tmdb"
)

func TestScanWithoutTMDBKeyStillIndexes(t *testing.T) {
	root := t.TempDir()
	mediaDir := filepath.Join(root, "movies")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "Pleasantville (1998).mkv"), []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(filepath.Join(root, "data", "tvstream.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := tmdb.New("", "es-ES", tmdb.WithLogger(logger))
	imageStore := images.NewStore(filepath.Join(root, "data", "cache", "images"), images.WithLogger(logger))
	metaService := metadata.NewService(client, st, imageStore, true, logger)

	cfg := config.Library{
		Folders:         []config.Folder{{Name: "Películas", Path: mediaDir, Kind: "movie"}},
		VideoExtensions: []string{".mkv"},
	}
	scanner := NewScanner(st, cfg, logger, WithMetadata(metaService))
	stats, err := scanner.Scan(context.Background())
	if err != nil {
		t.Fatalf("escanear sin TMDB: %v", err)
	}
	if stats.Added != 1 {
		t.Fatalf("esperaba 1 añadido: %+v", stats)
	}

	items, total, err := st.ListMovies("", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].Title != "Pleasantville" {
		t.Fatalf("biblioteca inesperada: total=%d items=%+v", total, items)
	}
	if items[0].TMDBID != nil {
		t.Fatalf("no debería haber TMDB sin clave: %+v", items[0])
	}
}
