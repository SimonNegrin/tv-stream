-- Fase 3: metadatos TMDB, revisión de series y stills de episodios.

ALTER TABLE series ADD COLUMN match_status TEXT NOT NULL DEFAULT 'auto'
  CHECK (match_status IN ('auto', 'review', 'manual', 'missing'));

-- Ruta estable de la carpeta de la serie. Evita duplicados cuando el título
-- se corrige manualmente y el nombre del archivo sigue siendo el original.
ALTER TABLE series ADD COLUMN path TEXT;

ALTER TABLE media ADD COLUMN still_path TEXT;

CREATE INDEX IF NOT EXISTS series_match_status_idx ON series(match_status);
CREATE UNIQUE INDEX IF NOT EXISTS series_path_idx ON series(path);

-- Caché de respuestas de TMDB. Se guarda el cuerpo JSON tal cual para poder
-- reutilizarlo también cuando la API no responde (lectura stale).
CREATE TABLE IF NOT EXISTS tmdb_cache (
  key        TEXT PRIMARY KEY,
  kind       TEXT NOT NULL,
  payload    BLOB NOT NULL,
  fetched_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS tmdb_cache_expires_idx ON tmdb_cache(expires_at);
