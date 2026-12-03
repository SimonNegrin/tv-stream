package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL      = "https://api.themoviedb.org/3"
	defaultUserAgent    = "TV-Stream/0.1 (self-hosted media server)"
	defaultTimeout      = 12 * time.Second
	defaultMaxAttempts  = 3
	defaultBackoff      = 350 * time.Millisecond
	defaultMaxJSONBytes = 4 << 20
)

var ErrDisabled = errors.New("TMDB no está configurado")

// APIError representa una respuesta de error de TMDB.
type APIError struct {
	Status  int
	Code    int
	Message string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("TMDB respondió %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("TMDB respondió %d", e.Status)
}

// Cache almacena respuestas JSON de TMDB. Las respuestas caducadas también se
// devuelven para usarlas como respaldo cuando no hay red.
type Cache interface {
	GetTMDB(key string) (payload []byte, expiresAt time.Time, ok bool, err error)
	PutTMDB(key, kind string, payload []byte, expiresAt time.Time) error
}

type Client struct {
	apiKey      string
	language    string
	baseURL     string
	userAgent   string
	httpClient  *http.Client
	cache       Cache
	log         *slog.Logger
	maxAttempts int
	backoff     time.Duration
	sem         chan struct{}
	throttle    *throttle
}

type Option func(*Client)

func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if strings.TrimSpace(baseURL) != "" {
			c.baseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

func WithCache(cache Cache) Option { return func(c *Client) { c.cache = cache } }

func WithLogger(logger *slog.Logger) Option {
	return func(c *Client) {
		if logger != nil {
			c.log = logger
		}
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if strings.TrimSpace(ua) != "" {
			c.userAgent = ua
		}
	}
}

// WithRetries configura el número total de intentos (incluido el primero).
func WithRetries(attempts int) Option {
	return func(c *Client) {
		if attempts > 0 {
			c.maxAttempts = attempts
		}
	}
}

func WithBackoff(backoff time.Duration) Option {
	return func(c *Client) {
		if backoff >= 0 {
			c.backoff = backoff
		}
	}
}

func WithMaxConcurrency(n int) Option {
	return func(c *Client) {
		if n > 0 {
			c.sem = make(chan struct{}, n)
		}
	}
}

func WithRateLimit(interval time.Duration) Option {
	return func(c *Client) {
		c.throttle = newThrottle(interval)
	}
}

func New(apiKey, language string, opts ...Option) *Client {
	if strings.TrimSpace(language) == "" {
		language = "es-ES"
	}
	c := &Client{
		apiKey:      strings.TrimSpace(apiKey),
		language:    language,
		baseURL:     defaultBaseURL,
		userAgent:   defaultUserAgent,
		httpClient:  &http.Client{Timeout: defaultTimeout},
		log:         slog.Default(),
		maxAttempts: defaultMaxAttempts,
		backoff:     defaultBackoff,
		sem:         make(chan struct{}, 4),
		throttle:    newThrottle(100 * time.Millisecond), // ~10 req/s
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) Enabled() bool { return c != nil && c.apiKey != "" }

func (c *Client) SearchMovie(ctx context.Context, query string, year int) ([]SearchMovieResult, error) {
	params := url.Values{}
	params.Set("query", query)
	if year > 0 {
		params.Set("year", strconv.Itoa(year))
	}
	var out struct {
		Results []SearchMovieResult `json:"results"`
	}
	if err := c.get(ctx, "search_movie", "/search/movie", params, 7*24*time.Hour, &out); err != nil {
		return nil, err
	}
	return out.Results, nil
}

func (c *Client) Movie(ctx context.Context, id int) (*Movie, error) {
	var out Movie
	if err := c.get(ctx, "movie", "/movie/"+strconv.Itoa(id), nil, 30*24*time.Hour, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SearchTV(ctx context.Context, query string, year int) ([]SearchTVResult, error) {
	params := url.Values{}
	params.Set("query", query)
	if year > 0 {
		params.Set("first_air_date_year", strconv.Itoa(year))
	}
	var out struct {
		Results []SearchTVResult `json:"results"`
	}
	if err := c.get(ctx, "search_tv", "/search/tv", params, 7*24*time.Hour, &out); err != nil {
		return nil, err
	}
	return out.Results, nil
}

func (c *Client) TV(ctx context.Context, id int) (*TV, error) {
	var out TV
	if err := c.get(ctx, "tv", "/tv/"+strconv.Itoa(id), nil, 30*24*time.Hour, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Season(ctx context.Context, tvID, season int) (*Season, error) {
	var out Season
	path := fmt.Sprintf("/tv/%d/season/%d", tvID, season)
	if err := c.get(ctx, "season", path, nil, 30*24*time.Hour, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) get(ctx context.Context, kind, endpoint string, params url.Values, ttl time.Duration, out any) error {
	if !c.Enabled() {
		return ErrDisabled
	}
	if params == nil {
		params = url.Values{}
	}
	params.Set("language", c.language)
	if kind == "search_movie" || kind == "search_tv" {
		params.Set("include_adult", "false")
	}

	cacheKey := cacheKey(kind, endpoint, params)
	var stale []byte
	if c.cache != nil {
		body, expiresAt, ok, err := c.cache.GetTMDB(cacheKey)
		if err != nil {
			c.log.Warn("leer caché TMDB", "kind", kind, "err", err)
		} else if ok {
			if time.Now().Before(expiresAt) {
				if err := json.Unmarshal(body, out); err == nil {
					return nil
				}
			}
			stale = body
		}
	}

	body, err := c.fetch(ctx, endpoint, params)
	if err != nil {
		if len(stale) > 0 {
			c.log.Warn("TMDB no disponible; se usa caché", "kind", kind, "err", err)
			if decodeErr := json.Unmarshal(stale, out); decodeErr == nil {
				return nil
			}
		}
		return err
	}

	if c.cache != nil {
		if err := c.cache.PutTMDB(cacheKey, kind, body, time.Now().Add(ttl)); err != nil {
			c.log.Warn("guardar caché TMDB", "kind", kind, "err", err)
		}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decodificar respuesta TMDB: %w", err)
	}
	return nil
}

func (c *Client) fetch(ctx context.Context, endpoint string, params url.Values) ([]byte, error) {
	query := cloneValues(params)
	query.Set("api_key", c.apiKey)
	requestURL := c.baseURL + endpoint + "?" + query.Encode()

	var lastErr error
	for attempt := 1; attempt <= c.maxAttempts; attempt++ {
		release, err := c.acquire(ctx)
		if err != nil {
			return nil, err
		}

		request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
		if err != nil {
			release()
			return nil, errors.New("no se pudo construir la petición a TMDB")
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("User-Agent", c.userAgent)

		response, err := c.httpClient.Do(request)
		release()
		if err != nil {
			lastErr = withoutURL(err)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt < c.maxAttempts {
				if err := sleepContext(ctx, c.backoffFor(attempt, 0)); err != nil {
					return nil, err
				}
				continue
			}
			break
		}

		body, readErr := io.ReadAll(io.LimitReader(response.Body, defaultMaxJSONBytes))
		response.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("leer respuesta TMDB: %w", readErr)
		}

		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return body, nil
		}

		apiErr := &APIError{Status: response.StatusCode}
		var envelope struct {
			StatusCode    int    `json:"status_code"`
			StatusMessage string `json:"status_message"`
		}
		if json.Unmarshal(body, &envelope) == nil {
			apiErr.Code = envelope.StatusCode
			apiErr.Message = envelope.StatusMessage
		}
		lastErr = apiErr

		if !retryableStatus(response.StatusCode) || attempt == c.maxAttempts {
			break
		}
		retryAfter := parseRetryAfter(response.Header.Get("Retry-After"))
		if err := sleepContext(ctx, c.backoffFor(attempt, retryAfter)); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) acquire(ctx context.Context) (func(), error) {
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	release := func() { <-c.sem }

	if c.throttle != nil {
		if err := c.throttle.wait(ctx); err != nil {
			release()
			return nil, err
		}
	}
	return release, nil
}

func (c *Client) backoffFor(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > 5*time.Second {
			return 5 * time.Second
		}
		return retryAfter
	}
	backoff := c.backoff * time.Duration(1<<(attempt-1))
	if backoff > 5*time.Second {
		backoff = 5 * time.Second
	}
	return backoff
}

// withoutURL elimina la URL de los errores de red para que la API key no
// pueda acabar en los logs.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		return urlErr.Err
	}
	return err
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func parseRetryAfter(value string) time.Duration {
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil {
		if d := time.Until(when); d > 0 {
			return d
		}
	}
	return 0
}

func cacheKey(kind, endpoint string, params url.Values) string {
	return kind + ":" + endpoint + "?" + params.Encode()
}

func cloneValues(values url.Values) url.Values {
	copied := make(url.Values, len(values))
	for key, items := range values {
		copied[key] = append([]string(nil), items...)
	}
	return copied
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type throttle struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
}

func newThrottle(interval time.Duration) *throttle {
	if interval <= 0 {
		return nil
	}
	return &throttle{interval: interval}
}

func (t *throttle) wait(ctx context.Context) error {
	t.mu.Lock()
	now := time.Now()
	wait := time.Duration(0)
	if t.next.After(now) {
		wait = t.next.Sub(now)
	}
	t.next = now.Add(wait).Add(t.interval)
	t.mu.Unlock()

	return sleepContext(ctx, wait)
}
