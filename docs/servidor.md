# Servidor

Servicio en Go que indexa la biblioteca, resuelve metadatos y entrega vídeo por HTTP. Es la única fuente de verdad del catálogo y del estado de reproducción.

## Estado

Implementado (Fases 1 y 3):

- Escaneo idempotente con `ffprobe`, parser de películas/series y subtítulos sidecar.
- SQLite con migraciones embebidas.
- API REST y streaming con `Range`.
- Emparejamiento por token y registro de dispositivos.
- Cliente TMDB con caché, matching, revisión manual e imágenes WebP.
- OpenAPI en `/api/v1/openapi.json`.

Pendiente: hub WebSocket de control (Fase 4).

## Responsabilidades

- Escanear las carpetas configuradas y detectar altas, cambios y bajas.
- Extraer metadatos técnicos con `ffprobe`.
- Identificar películas, series y episodios y enriquecerlos con TMDB.
- Servir vídeo, subtítulos e imágenes con caché y soporte de `Range`.
- Autenticar dispositivos y retransmitir el control por WebSocket.
- Ejecutar apagado y reinicio del equipo.

## Estructura

```
apps/server/
├── cmd/tvstreamd/main.go
├── internal/
│   ├── api/          # handlers huma, rutas de streaming, middleware, OpenAPI
│   ├── store/        # SQLite, migraciones embebidas, queries SQL
│   ├── library/      # walker, parser de nombres, ffprobe y escáner
│   ├── tmdb/         # cliente HTTP TMDB, tipos y caché
│   ├── metadata/     # scoring, enriquecido y coordinación de imágenes
│   ├── images/       # descarga, validación, WebP y escritura atómica
│   ├── system/       # info de red, MAC, shutdown/reboot
│   ├── config/       # carga y validación
│   ├── id/           # UUID v7, tokens y códigos
│   └── textutil/     # normalización de títulos
├── internal/store/migrations/ # 0001_init.sql, 0002_metadata.sql
├── config.dev.yaml
└── go.mod
```

Los módulos `catalog/`, `streaming/` y `control/` del diseño se integrarán en `library/`, `api/` y un futuro `control/` cuando lleguen sus fases.

## Configuración

`/etc/tvstream/config.yaml` (sobrescribible por variables `TVSTREAM_*`):

```yaml
server:
  listen: "0.0.0.0:8080"
  data_dir: "/var/lib/tvstream"
  log_level: "info"

library:
  folders:
    - name: "Películas"
      path: "/media/peliculas"
      kind: movie
    - name: "Series"
      path: "/media/series"
      kind: series
  video_extensions: [".mkv", ".mp4", ".avi", ".webm", ".m4v", ".mov", ".ts", ".m2ts"]
  min_size_mb: 50
  scan_on_start: true

metadata:
  tmdb_api_key: "..."
  language: "es-ES"
  auto_match: true

system:
  allow_shutdown: true
  wol_mac: "aa:bb:cc:dd:ee:ff"
```

### Configurar TMDB

1. Crea una API key v3 en <https://www.themoviedb.org/settings/api>.
2. Rellena `metadata.tmdb_api_key` en `config.yaml` o define `TVSTREAM_TMDB_API_KEY`.
3. Deja `metadata.auto_match: true` para que el escaneo identifique automáticamente. Con `false` no se buscan coincidencias automáticas, pero sigue funcionando la corrección manual por API.
4. Lanza un escaneo (`make scan` o `POST /library/scan?full=true`).

Sin clave no se hace ninguna llamada de red: se conservan los títulos del archivo y los placeholders. Pendiente de validar con una biblioteca real: porcentaje de aciertos automáticos (objetivo >90 %), calidad de las imágenes descargadas y comportamiento con una clave sujeta a rate limit.

## Escaneo de biblioteca

1. **Recorrido** de cada carpeta con `filepath.WalkDir`.
2. **Filtro** por extensión y tamaño mínimo.
3. **Detección de cambios** comparando `(path, size, mtime)` contra la tabla `media`.
4. **ffprobe** solo para archivos nuevos o modificados, con concurrencia limitada (`runtime.NumCPU()`).
5. **Parseo del nombre** para extraer título, año, temporada y episodio.
6. **Matching TMDB** si `auto_match` está activo.
7. **Persistencia** y descarga de carátulas/fondos a `data_dir/cache/images`.
8. **Bajas**: los archivos que ya no existen se marcan como `missing` (no se borran para conservar el progreso).

El escaneo es idempotente y se puede relanzar en cualquier momento. Se ejecuta en un job en segundo plano y expone su progreso por `GET /library/scan/{jobId}`. Con `?full=true` se ignora la caché de `(size, mtime)` y se reprocesa todo.

Las migraciones viven embebidas en el binario (`//go:embed migrations/*.sql`) y se aplican con un runner propio que registra la versión en `schema_migrations`.

### Reglas de parseo

Películas:

```
El señor de los anillos (2001).mkv
El.Senor.de.los.Anillos.2001.1080p.BluRay.mkv
Dune.Part.Two.2024.2160p.WEB-DL.mkv
```

Series:

```
Series/Breaking Bad/Season 01/Breaking Bad - S01E02 - Cat's in the Bag.mkv
Series/Dark/1x03.mkv
Series/The Wire/Temporada 2/The Wire S02E05.mkv
```

Limpieza antes de buscar: se eliminan tokens de calidad (`1080p`, `2160p`, `BluRay`, `WEB-DL`, `x264`, `HDR`), grupos de release, idiomas y corchetes. El año se detecta entre paréntesis o como token de 4 dígitos entre 1900 y el año actual + 1.

### Matching TMDB

- Búsqueda por título limpio y año; se comparan tanto el título localizado como el original.
- Normalización de títulos: minúsculas, sin acentos, sin puntuación y sin tokens de release.
- Puntuación: 72 % similitud de título, 24 % año (±1 tolerado) y 4 % popularidad.
- `match_status = auto` solo con puntuación alta, título suficientemente parecido y margen claro sobre el segundo candidato. Empate, año lejano o baja confianza → `match_status = review`.
- `missing` se reserva para archivos que ya no existen; no se usa para fallos de matching.
- Las series se resuelven una sola vez por carpeta. Después se consulta cada temporada (cacheada) para enriquecer nombre, sinopsis, valoración y still de los episodios. Un fallo de un episodio no aborta el escaneo.
- Los metadatos manuales no se sobrescriben en re-escaneos. Un `full=true` tampoco los pisa; la corrección explícita se hace por API.
- Caché SQLite de búsquedas (7 días), detalles y temporadas (30 días). Si TMDB no responde se usa la copia caducada como respaldo y el escaneo continúa.
- Override manual: `PATCH /media/{id}` o `PATCH /library/series/{id}` con `tmdbId`, `title` o `year`. Al enviar `tmdbId` se aplican metadatos e imágenes antes de responder.

### Cliente TMDB

- API v3 con `api_key`, `language` (por defecto `es-ES`) e `include_adult=false` en búsquedas.
- Timeout de 12 s, hasta 3 intentos con backoff exponencial para 429/5xx y respeto de `Retry-After`.
- User-Agent identificable, concurrencia máxima de 4 y límite aproximado de 10 peticiones/s.
- La API key nunca se registra en logs ni forma parte de las claves de caché.
- Si `metadata.tmdb_api_key` está vacía o `auto_match` es `false`, no se hacen llamadas y se conservan títulos/placeholders locales.

### Imágenes

- Se descargan pósters (500 px), fondos (1280 px) y stills (640 px) y se convierten a WebP con calidad 82.
- La escritura es atómica (temporal + `rename`) e idempotente: el nombre incluye un hash del recurso remoto, así que un mismo recurso no se vuelve a descargar.
- Se valida `Content-Type`, tamaño máximo (20 MB) y que el cuerpo se pueda decodificar como imagen.
- Si falla una descarga se conservan los metadatos y la UI usa el placeholder local.
- Las rutas públicas siguen siendo `/api/v1/images/{poster|backdrop|still}/{file}`.

## Streaming

El endpoint `GET /api/v1/media/{id}/stream` usa `http.ServeContent`, que implementa correctamente `Range`, `If-Range`, ETag y `Last-Modified`.

- `Content-Type` según extensión (`video/x-matroska`, `video/mp4`, `video/webm`…).
- Sin transcodificación: se envían los bytes originales.
- Los subtítulos sidecar (`.srt`, `.ass`, `.vtt`) se listan en `GET /media/{id}/subtitles` y se sirven como `text/plain` o `text/vtt`.
- mpv añade los subtítulos externos con `--sub-file=<url>`.
- Las rutas binarias (`/stream`, `/subtitles/{index}`, `/images/...`) se registran directamente en chi para usar `http.ServeContent`; por eso no aparecen en el OpenAPI generado.

## Control (hub WebSocket)

- Roles `client` (TV) y `remote` (móvil).
- Cada conexión se registra por `clientId`; los comandos de un mando se enrutan solo a su cliente.
- El servidor mantiene el último estado conocido de cada cliente para que un mando recién conectado pinte la UI al instante.
- Si el cliente se desconecta, los mandos reciben `client.offline`.

Detalle del protocolo en [api.md](api.md).

## Sistema

- `GET /system/info` devuelve `serverId`, `version`, `hostname`, `addresses`, `mac` y `broadcast`, necesarios para el QR y el Wake-on-LAN.
- `POST /system/shutdown` y `POST /system/reboot` ejecutan `systemctl poweroff` / `reboot` tras avisar al cliente. Requieren la regla polkit descrita en [despliegue.md](despliegue.md).

## Observabilidad

- Logs estructurados con `log/slog` (JSON en producción).
- `GET /health` para el health check del móvil y de systemd.
- Métricas básicas de escaneo y reproducción en los logs; Prometheus queda como extensión.

## Desarrollo

```sh
cd apps/server
go run ./cmd/tvstreamd --config ./config.dev.yaml
go run ./cmd/tvstreamd --config ./config.dev.yaml --scan             # escaneo puntual
go run ./cmd/tvstreamd --config ./config.dev.yaml --print-openapi    # OpenAPI por stdout
go test ./...
```

El servidor escucha en `http://localhost:8080` y publica el contrato en `/api/v1/openapi.json`.
