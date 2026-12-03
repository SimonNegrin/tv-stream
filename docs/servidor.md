# Servidor

Servicio en Go que indexa la biblioteca, resuelve metadatos y entrega vídeo por HTTP. Es la única fuente de verdad del catálogo y del estado de reproducción.

## Estado

Implementado (Fase 1):

- Escaneo idempotente con `ffprobe`, parser de películas/series y subtítulos sidecar.
- SQLite con migraciones embebidas.
- API REST y streaming con `Range`.
- Emparejamiento por token y registro de dispositivos.
- OpenAPI en `/api/v1/openapi.json`.

Pendiente: TMDB y carátulas (Fase 3) y hub WebSocket de control (Fase 4).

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
│   ├── system/       # info de red, MAC, shutdown/reboot
│   ├── config/       # carga y validación
│   ├── id/           # UUID v7, tokens y códigos
│   └── textutil/     # normalización de títulos
├── migrations/       # 0001_init.sql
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

- Búsqueda por título limpio y año.
- Puntuación: coincidencia normalizada del título, año ±1 y popularidad.
- Empate o baja confianza → `match_status = review` y se muestra en ajustes para corrección manual.
- Los resultados de búsqueda se cachean en SQLite para no repetir llamadas.
- Override manual: `PATCH /media/{id}` con `tmdbId`, `title` o `year`.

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
