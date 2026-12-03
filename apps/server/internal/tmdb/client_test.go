package tmdb

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type cacheItem struct {
	body      []byte
	expiresAt time.Time
}

type memoryCache struct {
	mu    sync.Mutex
	items map[string]cacheItem
	keys  []string
}

func newMemoryCache() *memoryCache {
	return &memoryCache{items: make(map[string]cacheItem)}
}

func (c *memoryCache) GetTMDB(key string) ([]byte, time.Time, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.items[key]
	return item.body, item.expiresAt, ok, nil
}

func (c *memoryCache) PutTMDB(key, _ string, payload []byte, expiresAt time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheItem{body: append([]byte(nil), payload...), expiresAt: expiresAt}
	c.keys = append(c.keys, key)
	return nil
}

func (c *memoryCache) setStale(key string, payload []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheItem{body: append([]byte(nil), payload...), expiresAt: time.Now().Add(-time.Hour)}
}

func (c *memoryCache) writes() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.keys)
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("leer fixture %s: %v", name, err)
	}
	return body
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSearchMovieAndCache(t *testing.T) {
	var (
		mu       sync.Mutex
		requests int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()

		if r.URL.Path != "/search/movie" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		for key, want := range map[string]string{
			"api_key":       "test-key",
			"language":      "es-ES",
			"include_adult": "false",
			"query":         "Pleasantville",
			"year":          "1998",
		} {
			if got := r.URL.Query().Get(key); got != want {
				t.Errorf("%s=%q, esperado %q", key, got, want)
			}
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "TV-Stream") {
			t.Errorf("user agent inesperado: %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, "search_movie.json"))
	}))
	defer server.Close()

	cache := newMemoryCache()
	client := New("test-key", "es-ES",
		WithBaseURL(server.URL),
		WithCache(cache),
		WithLogger(testLogger()),
		WithRetries(1),
		WithRateLimit(0),
	)

	first, err := client.SearchMovie(context.Background(), "Pleasantville", 1998)
	if err != nil {
		t.Fatalf("buscar película: %v", err)
	}
	if len(first) != 2 || first[0].ID != 2657 || first[0].Title != "Pleasantville" {
		t.Fatalf("resultados inesperados: %+v", first)
	}

	second, err := client.SearchMovie(context.Background(), "Pleasantville", 1998)
	if err != nil {
		t.Fatalf("buscar de nuevo: %v", err)
	}
	if len(second) != len(first) {
		t.Fatalf("respuesta cacheada distinta")
	}
	mu.Lock()
	gotRequests := requests
	mu.Unlock()
	if gotRequests != 1 {
		t.Fatalf("esperaba 1 petición HTTP, obtenidas %d", gotRequests)
	}
	for _, key := range cache.keys {
		if strings.Contains(key, "test-key") {
			t.Fatalf("la clave de caché contiene la API key: %s", key)
		}
	}
}

func TestMovieAndSeason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/movie/2657":
			_, _ = w.Write(fixture(t, "movie.json"))
		case "/tv/1396":
			_, _ = w.Write(fixture(t, "tv.json"))
		case "/tv/1396/season/1":
			_, _ = w.Write(fixture(t, "season.json"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := New("test-key", "es-ES",
		WithBaseURL(server.URL), WithLogger(testLogger()),
		WithRetries(1), WithRateLimit(0),
	)

	movie, err := client.Movie(context.Background(), 2657)
	if err != nil {
		t.Fatalf("detalle de película: %v", err)
	}
	if movie.Runtime != 124 || movie.Title != "Pleasantville" {
		t.Fatalf("película inesperada: %+v", movie)
	}

	tv, err := client.TV(context.Background(), 1396)
	if err != nil {
		t.Fatalf("detalle de serie: %v", err)
	}
	if tv.Name != "Breaking Bad" || tv.ID != 1396 {
		t.Fatalf("serie inesperada: %+v", tv)
	}

	season, err := client.Season(context.Background(), 1396, 1)
	if err != nil {
		t.Fatalf("temporada: %v", err)
	}
	if len(season.Episodes) != 2 || season.Episodes[0].Name != "Piloto" {
		t.Fatalf("temporada inesperada: %+v", season)
	}
}

func TestRetriesOn429And5xx(t *testing.T) {
	var (
		mu       sync.Mutex
		attempts int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attempts++
		current := attempts
		mu.Unlock()

		switch current {
		case 1:
			w.Header().Set("Retry-After", "0")
			http.Error(w, `{"status_message":"rate limited"}`, http.StatusTooManyRequests)
		case 2:
			http.Error(w, `{"status_message":"server error"}`, http.StatusInternalServerError)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(fixture(t, "movie.json"))
		}
	}))
	defer server.Close()

	client := New("test-key", "es-ES",
		WithBaseURL(server.URL), WithLogger(testLogger()),
		WithRetries(3), WithBackoff(time.Millisecond), WithRateLimit(0),
	)
	movie, err := client.Movie(context.Background(), 2657)
	if err != nil {
		t.Fatalf("se esperaba éxito tras reintentos: %v", err)
	}
	if movie.ID != 2657 {
		t.Fatalf("película inesperada: %+v", movie)
	}
	mu.Lock()
	got := attempts
	mu.Unlock()
	if got != 3 {
		t.Fatalf("esperaba 3 intentos, obtenidos %d", got)
	}
}

func TestRetriesExhausted(t *testing.T) {
	var (
		mu       sync.Mutex
		attempts int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attempts++
		mu.Unlock()
		http.Error(w, `{"status_message":"caído"}`, http.StatusBadGateway)
	}))
	defer server.Close()

	client := New("test-key", "es-ES",
		WithBaseURL(server.URL), WithLogger(testLogger()),
		WithRetries(3), WithBackoff(time.Millisecond), WithRateLimit(0),
	)
	_, err := client.Movie(context.Background(), 2657)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadGateway {
		t.Fatalf("esperaba APIError 502, obtenido %v", err)
	}
	mu.Lock()
	got := attempts
	mu.Unlock()
	if got != 3 {
		t.Fatalf("esperaba 3 intentos, obtenidos %d", got)
	}
}

func TestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, "movie.json"))
	}))
	defer server.Close()

	client := New("test-key", "es-ES",
		WithBaseURL(server.URL), WithLogger(testLogger()),
		WithHTTPClient(&http.Client{Timeout: 25 * time.Millisecond}),
		WithRetries(1), WithRateLimit(0),
	)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	_, err := client.Movie(ctx, 2657)
	if err == nil {
		t.Fatal("esperaba un timeout")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("el timeout tardó demasiado: %s", time.Since(start))
	}
}

func TestStaleCacheWhenAPIFails(t *testing.T) {
	params := url.Values{}
	params.Set("language", "es-ES")
	key := cacheKey("movie", "/movie/2657", params)

	cache := newMemoryCache()
	cache.setStale(key, fixture(t, "movie.json"))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "caído", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := New("test-key", "es-ES",
		WithBaseURL(server.URL), WithCache(cache), WithLogger(testLogger()),
		WithRetries(1), WithRateLimit(0),
	)
	movie, err := client.Movie(context.Background(), 2657)
	if err != nil {
		t.Fatalf("se esperaba la caché stale: %v", err)
	}
	if movie.ID != 2657 {
		t.Fatalf("película inesperada: %+v", movie)
	}
}

func TestNetworkErrorDoesNotLeakAPIKey(t *testing.T) {
	client := New("clave-secreta", "es-ES",
		WithBaseURL("http://127.0.0.1:1"), WithLogger(testLogger()),
		WithRetries(1), WithRateLimit(0),
	)
	_, err := client.Movie(context.Background(), 1)
	if err == nil {
		t.Fatal("esperaba un error de red")
	}
	if strings.Contains(err.Error(), "clave-secreta") || strings.Contains(err.Error(), "api_key") {
		t.Fatalf("el error filtra secretos: %v", err)
	}
}

func TestDisabledWithoutAPIKey(t *testing.T) {
	client := New("", "es-ES", WithLogger(testLogger()))
	if client.Enabled() {
		t.Fatal("no debería estar habilitado")
	}
	if _, err := client.SearchMovie(context.Background(), "Dune", 2021); !errors.Is(err, ErrDisabled) {
		t.Fatalf("esperaba ErrDisabled, obtenido %v", err)
	}
}
