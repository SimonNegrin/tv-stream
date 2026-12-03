# Datos

El servidor usa SQLite en modo WAL. Todo el estado vive en `data_dir`; no hay base de datos externa.

## Directorio de datos

```
/var/lib/tvstream/
├── tvstream.db
├── tvstream.db-wal
├── tvstream.db-shm
├── cache/
│   └── images/
│       ├── poster/
│       ├── backdrop/
│       └── still/
└── client.token          # token del cliente local (permisos 0600)
```

## Esquema

```sql
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;

CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE series (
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

CREATE TABLE media (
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
  audio_tracks    TEXT,              -- JSON
  subtitle_tracks TEXT,              -- JSON
  match_status    TEXT NOT NULL DEFAULT 'auto'
                  CHECK (match_status IN ('auto', 'review', 'manual', 'missing')),
  added_at        TEXT NOT NULL,
  updated_at      TEXT NOT NULL
);

CREATE INDEX media_kind_idx   ON media(kind);
CREATE INDEX media_series_idx ON media(series_id, season, episode);

CREATE TABLE progress (
  media_id    TEXT PRIMARY KEY REFERENCES media(id) ON DELETE CASCADE,
  position_ms INTEGER NOT NULL,
  duration_ms INTEGER NOT NULL,
  watched     INTEGER NOT NULL DEFAULT 0,
  updated_at  TEXT NOT NULL
);

CREATE TABLE devices (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  kind       TEXT NOT NULL CHECK (kind IN ('client', 'remote')),
  token_hash TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  last_seen  TEXT
);

CREATE TABLE pairing_codes (
  code       TEXT PRIMARY KEY,
  client_id  TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  used_at    TEXT
);

CREATE TABLE scan_jobs (
  id          TEXT PRIMARY KEY,
  status      TEXT NOT NULL CHECK (status IN ('queued', 'running', 'done', 'failed')),
  started_at  TEXT,
  finished_at TEXT,
  stats       TEXT                   -- JSON
);
```

### Búsqueda

Para el MVP basta con `LIKE` sobre `title` normalizado. Si la biblioteca crece:

```sql
CREATE VIRTUAL TABLE media_fts USING fts5(
  title, overview,
  content='media', content_rowid='rowid'
);
```

con triggers de sincronización en `INSERT`, `UPDATE` y `DELETE`.

### Campos JSON

`audio_tracks` y `subtitle_tracks` guardan arrays como los que devuelve la API:

```json
[
  { "index": 0, "codec": "eac3", "channels": 6, "language": "es", "title": "Dolby Digital Plus 5.1" }
]
```

Se guardan desnormalizados porque solo se leen junto al medio y no se consultan por separado.

## Migraciones

- Herramienta: **goose**, con los `.sql` embebidos en el binario (`//go:embed migrations`).
- Al arrancar, el servidor aplica migraciones pendientes antes de abrir la API.
- Cada migración es idempotente y con `Down` documentado, aunque en producción solo se aplican `Up`.

## Caché de imágenes

- TMDB sirve originales grandes; se descargan y convierten a **WebP**:
  - posters: 500 px de ancho
  - backdrops: 1280 px
  - stills: 640 px
- Nombre: `<kind>/<mediaId>.webp`; se sustituyen si cambia el `tmdb_id`.
- Se sirven con `Cache-Control: public, max-age=31536000, immutable`.
- Limpieza: un job semanal elimina imágenes sin `media` asociado.

## Backups

Copia consistente sin parar el servidor:

```sh
sqlite3 /var/lib/tvstream/tvstream.db ".backup '/var/backups/tvstream/tvstream-$(date +%F).db'"
```

Programado con un `systemd` timer diario y retención de 14 días. La biblioteca de vídeo no se copia aquí: se respalda aparte.

## Integridad

- `foreign_keys = ON` en cada conexión.
- `busy_timeout` para evitar `SQLITE_BUSY` con el hub WebSocket escribiendo progreso.
- Una sola conexión de escritura (pool de 1) y varias de lectura.
- El progreso se escribe como máximo cada 5 s por cliente, así que la carga de escritura es mínima.
