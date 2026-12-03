package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"tvstream/internal/api"
	"tvstream/internal/config"
	idgen "tvstream/internal/id"
	"tvstream/internal/library"
	"tvstream/internal/store"
)

var Version = "dev"

func main() {
	var (
		configPath   string
		printOpenAPI bool
		scanNow      bool
	)

	flag.StringVar(&configPath, "config", "config.yaml", "ruta al archivo de configuración")
	flag.BoolVar(&printOpenAPI, "print-openapi", false, "imprime el OpenAPI y sale")
	flag.BoolVar(&scanNow, "scan", false, "escanea la biblioteca y sale")
	flag.Parse()

	if err := run(configPath, printOpenAPI, scanNow); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(configPath string, printOpenAPI, scanNow bool) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	logger := newLogger(cfg.Server.LogLevel)

	st, err := store.Open(filepath.Join(cfg.Server.DataDir, "tvstream.db"))
	if err != nil {
		return err
	}
	defer st.Close()

	serverID, err := st.GetOrCreateSetting("server_id", idgen.New())
	if err != nil {
		return err
	}

	scanner := library.NewScanner(st, cfg.Library, logger)
	server := api.New(*cfg, st, scanner, logger, Version, serverID)

	if printOpenAPI {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(server.OpenAPI())
	}

	if scanNow {
		stats, err := scanner.Scan(context.Background())
		if err != nil {
			return err
		}
		body, _ := json.MarshalIndent(stats, "", "  ")
		fmt.Println(string(body))
		return nil
	}

	httpServer := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("servidor escuchando", "addr", cfg.Server.Listen, "version", Version)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	if cfg.Library.ScanOnStart {
		go func() {
			logger.Info("escaneo inicial de la biblioteca")
			stats, err := scanner.Scan(context.Background())
			if err != nil {
				logger.Error("escaneo inicial fallido", "err", err)
				return
			}
			logger.Info("escaneo inicial terminado",
				"added", stats.Added,
				"updated", stats.Updated,
				"skipped", stats.Skipped,
				"missing", stats.Missing,
			)
		}()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-stop:
	}

	logger.Info("apagando servidor")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return httpServer.Shutdown(ctx)
}

func newLogger(level string) *slog.Logger {
	var parsed slog.Level
	switch level {
	case "debug":
		parsed = slog.LevelDebug
	case "warn":
		parsed = slog.LevelWarn
	case "error":
		parsed = slog.LevelError
	default:
		parsed = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parsed}))
}
