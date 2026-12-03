package images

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
	"strings"
	"sync"
	"testing"

	"github.com/gen2brain/webp"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func pngFixture(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("crear PNG: %v", err)
	}
	return buf.Bytes()
}

func TestEnsureIsIdempotentAndWritesWebP(t *testing.T) {
	payload := pngFixture(t, 1000, 600)
	var (
		mu       sync.Mutex
		requests int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		if !strings.Contains(r.URL.Path, "/t/p/w780/") {
			t.Errorf("ruta de imagen inesperada: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	root := t.TempDir()
	store := NewStore(root, WithBaseURL(server.URL), WithLogger(testLogger()))

	name, err := store.Ensure(context.Background(), KindPoster, "media-1", "/poster.png")
	if err != nil {
		t.Fatalf("descargar imagen: %v", err)
	}
	if !strings.HasSuffix(name, ".webp") || !strings.HasPrefix(name, "media-1-") {
		t.Fatalf("nombre inesperado: %s", name)
	}
	path := filepath.Join(root, KindPoster, name)
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		t.Fatalf("imagen no escrita: %v", err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := webp.Decode(file)
	file.Close()
	if err != nil {
		t.Fatalf("WebP inválido: %v", err)
	}
	if decoded.Bounds().Dx() != 500 {
		t.Fatalf("ancho inesperado: %d", decoded.Bounds().Dx())
	}

	second, err := store.Ensure(context.Background(), KindPoster, "media-1", "/poster.png")
	if err != nil {
		t.Fatalf("segunda descarga: %v", err)
	}
	if second != name {
		t.Fatalf("nombre distinto: %s != %s", second, name)
	}
	mu.Lock()
	got := requests
	mu.Unlock()
	if got != 1 {
		t.Fatalf("esperaba 1 descarga, obtenidas %d", got)
	}

	// No deben quedar temporales tras publicar la imagen.
	entries, err := os.ReadDir(filepath.Join(root, KindPoster))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".image-") {
			t.Fatalf("quedó un temporal: %s", entry.Name())
		}
	}
}

func TestEnsureRejectsInvalidContentType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("no soy una imagen"))
	}))
	defer server.Close()

	store := NewStore(t.TempDir(), WithBaseURL(server.URL), WithLogger(testLogger()))
	if _, err := store.Ensure(context.Background(), KindStill, "episode-1", "/still.jpg"); err == nil {
		t.Fatal("esperaba error por content-type")
	}
}

func TestEnsureRejectsTooLargeImage(t *testing.T) {
	payload := pngFixture(t, 20, 20)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	store := NewStore(t.TempDir(),
		WithBaseURL(server.URL), WithMaxBytes(16), WithLogger(testLogger()),
	)
	if _, err := store.Ensure(context.Background(), KindPoster, "media-1", "/poster.png"); err == nil {
		t.Fatal("esperaba error por tamaño")
	}
}

func TestEnsureWithoutSourceIsNoop(t *testing.T) {
	store := NewStore(t.TempDir(), WithLogger(testLogger()))
	name, err := store.Ensure(context.Background(), KindPoster, "media-1", "")
	if err != nil || name != "" {
		t.Fatalf("esperaba no-op: name=%q err=%v", name, err)
	}
}
