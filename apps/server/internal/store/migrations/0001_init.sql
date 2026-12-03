CREATE TABLE IF NOT EXISTS settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS series (
  id            TEXT PRIMARY KEY,
  tmdb_id       INTEGER UNIQUE,
  title         TEXT NOT NULL,
  sort_title    TEXT,
  year          INTEGER,
  overview      TEXT,
  poster_path   TEXT,
  backdrop_path TEXT,
  rating        REAL,
  added_at      TEXT NOT NULL,
  updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS media (
  id              TEXT PRIMARY KEY,
  kind            TEXT NOT NULL CHECK (kind IN ('movie', 'episode')),
  series_id       TEXT REFERENCES series(id) ON DELETE CASCADE,
  season          INTEGER,
  episode         INTEGER,
  title           TEXT NOT NULL,
  sort_title      TEXT,
  year            INTEGER,
  tmdb_id         INTEGER,
  overview        TEXT,
  poster_path     TEXT,
  backdrop_path   TEXT,
  rating          REAL,
  runtime_ms      INTEGER,
  path            TEXT NOT NULL UNIQUE,
  size_bytes      INTEGER NOT NULL,
  mtime           INTEGER NOT NULL,
  duration_ms     INTEGER,
  video_codec     TEXT,
  width           INTEGER,
  height          INTEGER,
  audio_tracks    TEXT,
  subtitle_tracks TEXT,
  match_status    TEXT NOT NULL DEFAULT 'auto'
                  CHECK (match_status IN ('auto', 'review', 'manual', 'missing')),
  added_at        TEXT NOT NULL,
  updated_at      TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS media_kind_idx   ON media(kind);
CREATE INDEX IF NOT EXISTS media_series_idx ON media(series_id, season, episode);
CREATE INDEX IF NOT EXISTS media_path_idx   ON media(path);

CREATE TABLE IF NOT EXISTS progress (
  media_id    TEXT PRIMARY KEY REFERENCES media(id) ON DELETE CASCADE,
  position_ms INTEGER NOT NULL,
  duration_ms INTEGER NOT NULL,
  watched     INTEGER NOT NULL DEFAULT 0,
  updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  kind       TEXT NOT NULL CHECK (kind IN ('client', 'remote')),
  token_hash TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  last_seen  TEXT
);

CREATE TABLE IF NOT EXISTS pairing_codes (
  code       TEXT PRIMARY KEY,
  client_id  TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  used_at    TEXT
);

CREATE TABLE IF NOT EXISTS scan_jobs (
  id          TEXT PRIMARY KEY,
  status      TEXT NOT NULL CHECK (status IN ('queued', 'running', 'done', 'failed')),
  started_at  TEXT,
  finished_at TEXT,
  stats       TEXT
);
