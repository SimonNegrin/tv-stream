package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"tvstream/internal/config"
	"tvstream/internal/images"
	"tvstream/internal/library"
	"tvstream/internal/metadata"
	"tvstream/internal/store"
	"tvstream/internal/tmdb"
)

func TestReviewAndManualPatch(t *testing.T) {
	root := t.TempDir()
	cfg := *config.Default()
	cfg.Server.DataDir = filepath.Join(root, "data")
	cfg.Auth.Enabled = false

	st, err := store.Open(filepath.Join(cfg.Server.DataDir, "tvstream.db"))
	if err != nil {
		t.Fatalf("abrir store: %v", err)
	}
	defer st.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	scanner := library.NewScanner(st, cfg.Library, logger)
	server := New(cfg, st, scanner, logger, "test", "server-test")
	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	movie := store.NewMedia("movie", "/media/Dune (2021).mkv")
	movie.Title = "Dune"
	movie.SortTitle = "dune"
	year := 2021
	movie.Year = &year
	movie.SizeBytes = 10
	movie.Mtime = 1
	movie.MatchStatus = "review"
	if err := st.UpsertMedia(movie); err != nil {
		t.Fatal(err)
	}

	seriesYear := 2020
	seriesID, err := st.FindOrCreateSeriesForPath("Serie ambigua", &seriesYear, "/series/Serie ambigua")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`UPDATE series SET match_status = 'review' WHERE id = ?`, seriesID); err != nil {
		t.Fatal(err)
	}

	response, err := http.Get(ts.URL + "/api/v1/library/review")
	if err != nil {
		t.Fatal(err)
	}
	var review struct {
		Items []reviewItemView `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.NewDecoder(response.Body).Decode(&review); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || review.Total != 2 {
		t.Fatalf("revisión inesperada: status=%d body=%+v", response.StatusCode, review)
	}
	kinds := map[string]bool{}
	for _, item := range review.Items {
		kinds[item.Kind] = true
	}
	if !kinds["movie"] || !kinds["series"] {
		t.Fatalf("faltan tipos en revisión: %+v", review.Items)
	}

	patchBody := []byte(`{"title":"Dune: Parte dos","year":2024}`)
	request, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/media/"+movie.ID, bytes.NewReader(patchBody))
	request.Header.Set("Content-Type", "application/json")
	patched, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var detail mediaDetail
	if err := json.NewDecoder(patched.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	patched.Body.Close()
	if patched.StatusCode != http.StatusOK {
		t.Fatalf("PATCH medio status %d", patched.StatusCode)
	}
	if detail.Title != "Dune: Parte dos" || detail.MatchStatus != "manual" || detail.Year == nil || *detail.Year != 2024 {
		t.Fatalf("medio parcheado inesperado: %+v", detail)
	}

	seriesBody := []byte(`{"title":"Serie corregida","year":2021}`)
	request, _ = http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/library/series/"+seriesID, bytes.NewReader(seriesBody))
	request.Header.Set("Content-Type", "application/json")
	patchedSeries, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var series seriesDetail
	if err := json.NewDecoder(patchedSeries.Body).Decode(&series); err != nil {
		t.Fatal(err)
	}
	patchedSeries.Body.Close()
	if patchedSeries.StatusCode != http.StatusOK {
		t.Fatalf("PATCH serie status %d", patchedSeries.StatusCode)
	}
	if series.Title != "Serie corregida" || series.MatchStatus != "manual" {
		t.Fatalf("serie parcheada inesperada: %+v", series)
	}

	// La revisión queda vacía tras corregir ambos elementos.
	response, err = http.Get(ts.URL + "/api/v1/library/review")
	if err != nil {
		t.Fatal(err)
	}
	var empty struct {
		Total int `json:"total"`
	}
	_ = json.NewDecoder(response.Body).Decode(&empty)
	response.Body.Close()
	if empty.Total != 0 {
		t.Fatalf("la revisión debería estar vacía: %+v", empty)
	}
}

func TestPatchMediaWithTMDBID(t *testing.T) {
	movieBody, err := os.ReadFile(filepath.Join("..", "tmdb", "testdata", "movie.json"))
	if err != nil {
		t.Fatal(err)
	}
	tmdbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/movie/2657" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(movieBody)
	}))
	defer tmdbServer.Close()

	img := image.NewRGBA(image.Rect(0, 0, 40, 60))
	for y := 0; y < 60; y++ {
		for x := 0; x < 40; x++ {
			img.Set(x, y, color.RGBA{R: 120, G: uint8(x), B: uint8(y), A: 255})
		}
	}
	var pngBody bytes.Buffer
	if err := png.Encode(&pngBody, img); err != nil {
		t.Fatal(err)
	}
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBody.Bytes())
	}))
	defer imageServer.Close()

	root := t.TempDir()
	cfg := *config.Default()
	cfg.Server.DataDir = filepath.Join(root, "data")
	cfg.Auth.Enabled = false

	st, err := store.Open(filepath.Join(cfg.Server.DataDir, "tvstream.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := tmdb.New("test-key", "es-ES",
		tmdb.WithBaseURL(tmdbServer.URL), tmdb.WithCache(st),
		tmdb.WithLogger(logger), tmdb.WithRetries(1), tmdb.WithRateLimit(0),
	)
	imageStore := images.NewStore(filepath.Join(cfg.Server.DataDir, "cache", "images"),
		images.WithBaseURL(imageServer.URL), images.WithLogger(logger),
	)
	metaService := metadata.NewService(client, st, imageStore, false, logger)
	scanner := library.NewScanner(st, cfg.Library, logger, library.WithMetadata(metaService))
	server := New(cfg, st, scanner, logger, "test", "server-test", WithMetadata(metaService))
	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	movie := store.NewMedia("movie", "/media/Pleasantville (1998).mkv")
	movie.Title = "Pleasantville"
	movie.SizeBytes = 10
	movie.Mtime = 1
	if err := st.UpsertMedia(movie); err != nil {
		t.Fatal(err)
	}

	request, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/media/"+movie.ID,
		bytes.NewReader([]byte(`{"tmdbId":2657}`)))
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("PATCH tmdbId status %d", response.StatusCode)
	}
	var detail mediaDetail
	if err := json.NewDecoder(response.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	stored, err := st.GetMedia(movie.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.MatchStatus != "manual" || stored.TMDBID == nil || *stored.TMDBID != 2657 {
		t.Fatalf("match manual inesperado: detail=%+v stored=%+v", detail, stored)
	}
	if detail.Overview == "" || detail.Rating == nil || detail.PosterURL == "" || detail.BackdropURL == "" {
		t.Fatalf("metadatos o imágenes incompletos: %+v", detail)
	}
}

func TestPatchTMDBWithoutService(t *testing.T) {
	root := t.TempDir()
	cfg := *config.Default()
	cfg.Server.DataDir = filepath.Join(root, "data")
	cfg.Auth.Enabled = false

	st, err := store.Open(filepath.Join(cfg.Server.DataDir, "tvstream.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := New(cfg, st, library.NewScanner(st, cfg.Library, logger), logger, "test", "server-test")
	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	movie := store.NewMedia("movie", "/media/Dune (2021).mkv")
	movie.Title = "Dune"
	movie.SizeBytes = 10
	movie.Mtime = 1
	if err := st.UpsertMedia(movie); err != nil {
		t.Fatal(err)
	}

	request, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/media/"+movie.ID,
		bytes.NewReader([]byte(`{"tmdbId":438631}`)))
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperaba 400 sin TMDB, obtenido %d", response.StatusCode)
	}
}
