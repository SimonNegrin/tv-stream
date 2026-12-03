package images

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gen2brain/webp"
	"golang.org/x/image/draw"
)

const (
	KindPoster   = "poster"
	KindBackdrop = "backdrop"
	KindStill    = "still"

	defaultBaseURL  = "https://image.tmdb.org"
	defaultMaxBytes = 20 << 20
	defaultQuality  = 82
)

// Encoder abstrae la conversión a WebP para poder sustituirla en tests.
type Encoder interface {
	Encode(w io.Writer, img image.Image) error
}

type WebPEncoder struct {
	Quality int
}

func (e WebPEncoder) Encode(w io.Writer, img image.Image) error {
	quality := e.Quality
	if quality <= 0 {
		quality = defaultQuality
	}
	return webp.Encode(w, img, webp.Options{Quality: quality, Method: 4})
}

type Store struct {
	root       string
	baseURL    string
	httpClient *http.Client
	maxBytes   int64
	widths     map[string]int
	encoder    Encoder
	log        *slog.Logger
	sem        chan struct{}
}

type Option func(*Store)

func WithBaseURL(baseURL string) Option {
	return func(s *Store) {
		if strings.TrimSpace(baseURL) != "" {
			s.baseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(s *Store) {
		if client != nil {
			s.httpClient = client
		}
	}
}

func WithMaxBytes(max int64) Option {
	return func(s *Store) {
		if max > 0 {
			s.maxBytes = max
		}
	}
}

func WithEncoder(encoder Encoder) Option {
	return func(s *Store) {
		if encoder != nil {
			s.encoder = encoder
		}
	}
}

func WithLogger(logger *slog.Logger) Option {
	return func(s *Store) {
		if logger != nil {
			s.log = logger
		}
	}
}

func NewStore(root string, opts ...Option) *Store {
	s := &Store{
		root:       root,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		maxBytes:   defaultMaxBytes,
		widths: map[string]int{
			KindPoster:   500,
			KindBackdrop: 1280,
			KindStill:    640,
		},
		encoder: WebPEncoder{Quality: defaultQuality},
		log:     slog.Default(),
		sem:     make(chan struct{}, 4),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Store) Root() string { return s.root }

// Ensure descarga y convierte una imagen si no existe ya el mismo recurso.
// Devuelve el nombre de archivo (sin directorio) que debe guardarse en SQLite.
func (s *Store) Ensure(ctx context.Context, kind, entityID, sourcePath string) (string, error) {
	if sourcePath == "" || entityID == "" {
		return "", nil
	}
	width, ok := s.widths[kind]
	if !ok {
		return "", fmt.Errorf("tipo de imagen desconocido %q", kind)
	}

	dir := filepath.Join(s.root, kind)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("crear caché de imágenes: %w", err)
	}

	name := filename(kind, entityID, sourcePath, width)
	target := filepath.Join(dir, name)
	if exists(target) {
		return name, nil
	}

	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { <-s.sem }()

	// Otra descarga concurrente puede haber terminado mientras esperábamos.
	if exists(target) {
		return name, nil
	}

	body, err := s.download(ctx, kind, sourcePath)
	if err != nil {
		return "", err
	}

	source, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("decodificar imagen TMDB: %w", err)
	}
	img := resize(source, width)

	if err := writeAtomic(dir, target, func(w io.Writer) error {
		return s.encoder.Encode(w, img)
	}); err != nil {
		return "", err
	}
	return name, nil
}

func (s *Store) download(ctx context.Context, kind, sourcePath string) ([]byte, error) {
	size := "w780"
	if kind == KindBackdrop {
		size = "w1280"
	}
	url := s.baseURL + "/t/p/" + size + "/" + strings.TrimLeft(sourcePath, "/")

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "image/*")
	request.Header.Set("User-Agent", "TV-Stream/0.1 (self-hosted media server)")

	response, err := s.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("descargar imagen TMDB: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("descargar imagen TMDB: HTTP %d", response.StatusCode)
	}
	contentType := response.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		return nil, fmt.Errorf("content-type de imagen no válido: %q", contentType)
	}
	if response.ContentLength > s.maxBytes {
		return nil, fmt.Errorf("imagen demasiado grande: %d bytes", response.ContentLength)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, s.maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("leer imagen TMDB: %w", err)
	}
	if int64(len(body)) > s.maxBytes {
		return nil, fmt.Errorf("imagen demasiado grande: supera %d bytes", s.maxBytes)
	}
	return body, nil
}

func filename(kind, entityID, sourcePath string, width int) string {
	sum := sha256.Sum256([]byte(kind + "|" + sourcePath + "|" + fmt.Sprint(width)))
	return fmt.Sprintf("%s-%x.webp", safeID(entityID), sum[:6])
}

func safeID(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			builder.WriteRune(r)
		}
	}
	if builder.Len() == 0 {
		return "image"
	}
	return builder.String()
}

func resize(source image.Image, width int) image.Image {
	bounds := source.Bounds()
	if bounds.Dx() <= width {
		return source
	}
	height := bounds.Dy() * width / bounds.Dx()
	if height < 1 {
		height = 1
	}
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(target, target.Bounds(), source, bounds, draw.Over, nil)
	return target
}

func writeAtomic(dir, target string, encode func(io.Writer) error) error {
	temp, err := os.CreateTemp(dir, ".image-*.tmp")
	if err != nil {
		return fmt.Errorf("crear archivo temporal de imagen: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if err := encode(temp); err != nil {
		temp.Close()
		return fmt.Errorf("convertir imagen a WebP: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("sincronizar imagen: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("cerrar imagen temporal: %w", err)
	}
	if err := os.Chmod(tempName, 0o644); err != nil {
		return fmt.Errorf("permisos de imagen: %w", err)
	}
	if err := os.Rename(tempName, target); err != nil {
		return fmt.Errorf("publicar imagen: %w", err)
	}
	return nil
}

func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}
