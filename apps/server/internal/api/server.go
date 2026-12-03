package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tvstream/internal/config"
	"tvstream/internal/id"
	"tvstream/internal/library"
	"tvstream/internal/metadata"
	"tvstream/internal/store"
)

type ctxKey string

const (
	ctxKeyRequest ctxKey = "request"
	ctxKeyDevice  ctxKey = "device"
)

type Server struct {
	cfg      config.Config
	store    *store.Store
	scanner  *library.Scanner
	log      *slog.Logger
	version  string
	serverID string
	api      huma.API
	router   chi.Router
	scanning atomic.Bool
	meta     *metadata.Service
}

type Option func(*Server)

func WithMetadata(service *metadata.Service) Option {
	return func(s *Server) {
		if service != nil {
			s.meta = service
		}
	}
}

func New(cfg config.Config, st *store.Store, scanner *library.Scanner, logger *slog.Logger, version, serverID string, opts ...Option) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	router := chi.NewMux()
	s := &Server{
		cfg:      cfg,
		store:    st,
		scanner:  scanner,
		log:      logger,
		version:  version,
		serverID: serverID,
		router:   router,
	}
	for _, opt := range opts {
		opt(s)
	}

	// El middleware debe registrarse antes que las rutas en chi.
	router.Use(s.withRequest)
	router.Use(s.cors)
	router.Use(s.logging)
	router.Use(s.auth)

	hcfg := huma.DefaultConfig("TV-Stream API", version)
	// Sin SchemaLinkTransformer: evita el campo $schema en cada respuesta.
	hcfg.CreateHooks = nil
	hcfg.OpenAPIPath = "/api/v1/openapi.json"
	hcfg.DocsPath = "/api/v1/docs"
	hcfg.SchemasPath = "/api/v1/schemas"
	hcfg.Servers = []*huma.Server{{URL: "/"}}
	hcfg.Info.Description = "Servidor de la plataforma TV-Stream: biblioteca, metadatos y streaming local."

	s.api = humachi.New(router, hcfg)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	s.registerLibrary()
	s.registerMedia()
	s.registerAuth()
	s.registerSystem()
	s.registerStream()
	return s
}

func (s *Server) Handler() http.Handler  { return s.router }
func (s *Server) OpenAPI() *huma.OpenAPI { return s.api.OpenAPI() }
func (s *Server) Version() string        { return s.version }
func (s *Server) ServerID() string       { return s.serverID }

func (s *Server) withRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), ctxKeyRequest, r)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	allowAll := false
	allowed := make(map[string]bool, len(s.cfg.Server.CORSOrigins))
	for _, origin := range s.cfg.Server.CORSOrigins {
		if origin == "*" {
			allowAll = true
		}
		allowed[origin] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowAll || allowed[origin]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Range")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Accept-Ranges")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(wrapped, r)
		s.log.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.Status(),
			"bytes", wrapped.BytesWritten(),
			"dur", time.Since(start).Round(time.Millisecond).String(),
		)
	})
}

func (s *Server) auth(next http.Handler) http.Handler {
	if !s.cfg.Auth.Enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		token := bearerToken(r)
		if token == "" {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "falta el token")
			return
		}
		device, err := s.store.DeviceByTokenHash(id.HashToken(token))
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "token inválido")
			return
		}
		ctx := context.WithValue(r.Context(), ctxKeyDevice, device)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublicPath(path string) bool {
	switch {
	case path == "/health":
		return true
	case path == "/api/v1/openapi.json":
		return true
	case strings.HasPrefix(path, "/api/v1/docs"):
		return true
	case strings.HasPrefix(path, "/api/v1/schemas"):
		return true
	case path == "/api/v1/pair":
		return true
	case path == "/api/v1/pairing/code":
		return true
	case path == "/api/v1/clients/bootstrap":
		return true
	default:
		return false
	}
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if header == "" {
		return ""
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}

func requestFrom(ctx context.Context) *http.Request {
	r, _ := ctx.Value(ctxKeyRequest).(*http.Request)
	return r
}

func deviceFrom(ctx context.Context) *store.Device {
	d, _ := ctx.Value(ctxKeyDevice).(*store.Device)
	return d
}

func writeJSONError(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": status,
		"title":  title,
		"detail": detail,
	})
}
