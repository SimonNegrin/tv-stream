package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   Server   `yaml:"server"`
	Library  Library  `yaml:"library"`
	Metadata Metadata `yaml:"metadata"`
	Auth     Auth     `yaml:"auth"`
	System   System   `yaml:"system"`
}

type Server struct {
	Listen      string   `yaml:"listen"`
	DataDir     string   `yaml:"data_dir"`
	LogLevel    string   `yaml:"log_level"`
	CORSOrigins []string `yaml:"cors_origins"`
	PublicURL   string   `yaml:"public_url"`
}

type Folder struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
	Kind string `yaml:"kind"` // movie | series
}

type Library struct {
	Folders         []Folder `yaml:"folders"`
	VideoExtensions []string `yaml:"video_extensions"`
	MinSizeMB       int64    `yaml:"min_size_mb"`
	ScanOnStart     bool     `yaml:"scan_on_start"`
}

type Metadata struct {
	TMDBAPIKey string `yaml:"tmdb_api_key"`
	Language   string `yaml:"language"`
	AutoMatch  bool   `yaml:"auto_match"`
}

type Auth struct {
	Enabled bool `yaml:"enabled"`
}

type System struct {
	AllowShutdown bool   `yaml:"allow_shutdown"`
	WOLMac        string `yaml:"wol_mac"`
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("leer configuración: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parsear configuración: %w", err)
	}

	cfg.applyDefaults()
	cfg.applyEnv()

	base, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("resolver directorio de configuración: %w", err)
	}
	cfg.resolvePaths(base)

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Default() *Config {
	cfg := &Config{}
	cfg.applyDefaults()
	return cfg
}

func (c *Config) applyDefaults() {
	if c.Server.Listen == "" {
		c.Server.Listen = "127.0.0.1:8080"
	}
	if c.Server.DataDir == "" {
		c.Server.DataDir = "./.data"
	}
	if c.Server.LogLevel == "" {
		c.Server.LogLevel = "info"
	}
	if len(c.Server.CORSOrigins) == 0 {
		c.Server.CORSOrigins = []string{"*"}
	}
	if len(c.Library.VideoExtensions) == 0 {
		c.Library.VideoExtensions = []string{
			".mkv", ".mp4", ".avi", ".webm", ".m4v", ".mov", ".ts", ".m2ts", ".wmv", ".flv",
		}
	}
	for i := range c.Library.Folders {
		if c.Library.Folders[i].Kind == "" {
			c.Library.Folders[i].Kind = "movie"
		}
	}
	if c.Metadata.Language == "" {
		c.Metadata.Language = "es-ES"
	}
}

func (c *Config) applyEnv() {
	if v := os.Getenv("TVSTREAM_LISTEN"); v != "" {
		c.Server.Listen = v
	}
	if v := os.Getenv("TVSTREAM_DATA_DIR"); v != "" {
		c.Server.DataDir = v
	}
	if v := os.Getenv("TVSTREAM_LOG_LEVEL"); v != "" {
		c.Server.LogLevel = v
	}
	if v := os.Getenv("TVSTREAM_TMDB_API_KEY"); v != "" {
		c.Metadata.TMDBAPIKey = v
	}
	if v := os.Getenv("TVSTREAM_AUTH_ENABLED"); v != "" {
		c.Auth.Enabled = v == "1" || strings.EqualFold(v, "true")
	}
}

func (c *Config) resolvePaths(base string) {
	c.Server.DataDir = resolve(base, c.Server.DataDir)
	for i := range c.Library.Folders {
		c.Library.Folders[i].Path = resolve(base, c.Library.Folders[i].Path)
	}
}

func resolve(base, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Clean(filepath.Join(base, path))
}

func (c *Config) Validate() error {
	for _, folder := range c.Library.Folders {
		if folder.Path == "" {
			return errors.New("biblioteca: carpeta sin path")
		}
		if folder.Kind != "movie" && folder.Kind != "series" {
			return fmt.Errorf("biblioteca: kind inválido %q (movie|series)", folder.Kind)
		}
	}
	switch c.Server.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log_level inválido %q", c.Server.LogLevel)
	}
	if c.Library.MinSizeMB < 0 {
		return errors.New("min_size_mb no puede ser negativo")
	}
	return nil
}
