# API

Contrato único entre servidor, cliente y mando. El servidor genera OpenAPI 3.1 con [huma](https://huma.rocks/) y de ahí se generan los tipos TypeScript de `packages/shared`.

> **Estado:** los endpoints REST de biblioteca, medios y metadatos están implementados (Fases 1 y 3). El protocolo WebSocket se implementará en la Fase 4.

## Convenciones

- Base: `http://<host>:8080/api/v1`.
- Formato: JSON (`application/json; charset=utf-8`).
- Autenticación: `Authorization: Bearer <token>`.
- Fechas: ISO 8601 UTC.
- Identificadores: UUID v7 en texto.
- Errores:

```json
{
  "status": 404,
  "title": "not_found",
  "detail": "media no encontrada",
  "instance": "/api/v1/media/abc"
}
```

- Paginación por `limit` (máx. 100) y `offset`; la respuesta incluye `total`.

## Autenticación

| Flujo | Detalle |
|---|---|
| Bootstrap del cliente | `POST /clients/bootstrap` aceptado **solo** desde `127.0.0.1`/`::1`; devuelve un token de cliente. |
| Emparejamiento del mando | Código efímero de 6 dígitos → token propio del dispositivo. |
| Revocación | `DELETE /devices/{id}` invalida el token al instante. |

Los tokens se guardan hasheados (SHA-256 + salt) en SQLite. El código de emparejamiento caduca a los 5 minutos, es de un solo uso y está limitado a 5 intentos por minuto y por IP.

## REST

### Salud y contrato

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/health` | Estado del servidor (sin auth). |
| GET | `/openapi.json` | Especificación OpenAPI 3.1. |

### Emparejamiento y dispositivos

| Método | Ruta | Descripción |
|---|---|---|
| POST | `/pairing/code` | El cliente pide un código. Devuelve `{ code, expiresAt }`. |
| POST | `/pair` | Canjea `{ code, deviceName, kind }` → `{ token, serverId, clientId }`. |
| GET | `/devices` | Lista dispositivos vinculados. |
| DELETE | `/devices/{id}` | Revoca un dispositivo. |

### Biblioteca

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/library/movies?q=&sort=&limit=&offset=` | Películas. |
| GET | `/library/series?q=&limit=&offset=` | Series. |
| GET | `/library/series/{id}` | Serie con temporadas y episodios. |
| PATCH | `/library/series/{id}` | Corrección manual de una serie (`title`, `year`, `tmdbId`). |
| GET | `/library/review?limit=&offset=` | Medios y series con `match_status = review`. |
| GET | `/library/recent` | Añadidos recientes. |
| GET | `/library/continue` | Continuar viendo. |
| POST | `/library/scan?full=true` | Lanza un escaneo; `full` fuerza el reprocesado. |
| GET | `/library/scan/{jobId}` | Estado y estadísticas del escaneo. |

### Medios

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/media/{id}` | Ficha completa, pistas y progreso. |
| PATCH | `/media/{id}` | Corrección manual de metadatos. Con `tmdbId` aplica detalle e imágenes de TMDB. |
| GET | `/media/{id}/stream` | Vídeo con `Range`. |
| GET | `/media/{id}/subtitles` | Subtítulos sidecar disponibles. |
| GET | `/media/{id}/subtitles/{index}` | Descarga del subtítulo. |
| PUT | `/media/{id}/progress` | Guarda `{ positionMs, durationMs }`. |

`/stream`, `/subtitles/{index}` e `/images/...` son rutas binarias servidas fuera de huma para poder usar `http.ServeContent`; no aparecen en el OpenAPI generado.

Los medios pueden incluir `stillUrl` (episodios) además de `posterUrl`/`backdropUrl`. Las series incluyen `rating` y `matchStatus`. Son campos aditivos: los clientes antiguos pueden ignorarlos.

### Revisión de metadatos

`GET /library/review?limit=50&offset=0` devuelve películas, episodios y series pendientes:

```json
{
  "items": [
    {
      "kind": "series",
      "id": "0192f3...",
      "title": "The Office",
      "year": 2005,
      "tmdbId": 2316,
      "matchStatus": "review",
      "posterUrl": "/api/v1/images/poster/0192f3....webp"
    },
    {
      "kind": "movie",
      "id": "0192f4...",
      "title": "Dune",
      "year": 2021,
      "matchStatus": "review"
    }
  ],
  "total": 2
}
```

### Corrección manual

```http
PATCH /api/v1/media/0192f4... HTTP/1.1
Content-Type: application/json

{ "title": "Dune: Parte dos", "year": 2024, "tmdbId": 693134 }
```

Si se envía `tmdbId`, el servidor consulta TMDB, descarga las imágenes y responde con la ficha actualizada. Si TMDB no está configurado devuelve `400`; si la consulta falla, `502`. La corrección queda con `matchStatus = manual` y no se sobrescribe en escaneos posteriores. Para series se usa el mismo cuerpo contra `PATCH /api/v1/library/series/{id}`; los episodios se enriquecen sin bloquear la respuesta si falla una temporada.

### Sistema

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/system/info` | `serverId`, `version`, `hostname`, `addresses[]`, `mac`, `broadcast`. |
| POST | `/system/shutdown` | Apaga el equipo. |
| POST | `/system/reboot` | Reinicia el equipo. |

## Ejemplos

### Ficha de un medio

```http
GET /api/v1/media/0192f3... HTTP/1.1
Authorization: Bearer <token>
```

```json
{
  "id": "0192f3...",
  "kind": "movie",
  "title": "Dune: Parte dos",
  "year": 2024,
  "overview": "Paul Atreides se une a los Fremen...",
  "posterUrl": "/api/v1/images/poster/0192f3.webp",
  "backdropUrl": "/api/v1/images/backdrop/0192f3.webp",
  "runtimeMs": 9960000,
  "video": { "codec": "hevc", "width": 1920, "height": 1080 },
  "audio": [
    { "index": 0, "codec": "eac3", "channels": 6, "language": "es" },
    { "index": 1, "codec": "dts", "channels": 6, "language": "en" }
  ],
  "subtitles": [
    { "index": 0, "language": "es", "format": "srt", "url": "/api/v1/media/0192f3.../subtitles/0" }
  ],
  "progress": { "positionMs": 1200000, "durationMs": 9960000, "watched": false }
}
```

### Stream con `Range`

```http
GET /api/v1/media/0192f3.../stream HTTP/1.1
Range: bytes=0-1048575
```

```http
HTTP/1.1 206 Partial Content
Content-Type: video/x-matroska
Content-Range: bytes 0-1048575/8421388288
Accept-Ranges: bytes
```

### Guardar progreso

```http
PUT /api/v1/media/0192f3.../progress
Content-Type: application/json

{ "positionMs": 1260000, "durationMs": 9960000 }
```

## WebSocket

### Conexiones

- Cliente TV: `ws://<host>:8080/api/v1/ws/client?token=<token>`
- Mando: `ws://<host>:8080/api/v1/ws/remote?token=<token>`

Ambos envían primero un `hello` con su rol. El servidor responde con `hello.ok` y, en el caso del mando, con el estado actual del cliente.

### Sobre

```json
{
  "v": 1,
  "id": "0192f4...",
  "type": "command",
  "name": "seek",
  "payload": { "positionMs": 600000 }
}
```

### Tipos

| Tipo | Dirección | Uso |
|---|---|---|
| `hello` / `hello.ok` | ambos | Identificación y versión del protocolo. |
| `state` | cliente → servidor → mandos | Estado de reproducción. |
| `command` | mando → servidor → cliente | Acción a ejecutar. |
| `ack` | cliente → servidor → mando | Confirmación con resultado. |
| `error` | cualquiera | Fallo con `code` y `detail`. |
| `clients` | servidor → mandos | Clientes vinculados y estado online. |
| `client.offline` | servidor → mandos | El cliente se ha desconectado. |

### Estado

```json
{
  "v": 1,
  "type": "state",
  "payload": {
    "status": "playing",
    "mediaId": "0192f3...",
    "positionMs": 1260000,
    "durationMs": 9960000,
    "volume": 80,
    "muted": false,
    "audioTrack": 0,
    "subtitleTrack": 1
  }
}
```

`status` ∈ `idle | browsing | playing | paused | buffering | error`.

### Comandos

| `name` | `payload` | Efecto |
|---|---|---|
| `play` | `{ "mediaId": "..." }` | Reproduce un medio. |
| `pause` / `resume` / `toggle` | — | Control de pausa. |
| `stop` | — | Detiene y vuelve a la biblioteca. |
| `seek` | `{ "positionMs": n }` o `{ "deltaMs": n }` | Salto absoluto o relativo. |
| `volume.set` | `{ "value": 0..100 }` | Volumen absoluto. |
| `volume.delta` | `{ "delta": -5 }` | Volumen relativo. |
| `mute` | `{ "muted": true }` | Silencio. |
| `audio.track` | `{ "index": n }` | Cambia pista de audio. |
| `subtitle.track` | `{ "index": n }` | Cambia subtítulo (`-1` desactiva). |
| `subtitle.toggle` | — | Activa/desactiva subtítulos. |
| `nav.up` \| `nav.down` \| `nav.left` \| `nav.right` | — | Navegación. |
| `nav.select` \| `nav.back` \| `nav.home` | — | Acciones de foco. |
| `system.shutdown` \| `system.reboot` | — | Energía (también por REST). |

### Ejemplo de comando

```json
{ "v": 1, "id": "0192f5...", "type": "command", "name": "play", "payload": { "mediaId": "0192f3..." } }
```

```json
{ "v": 1, "id": "0192f5...", "type": "ack", "payload": { "ok": true } }
```

## Generación de tipos

```sh
# servidor
go run ./cmd/tvstreamd --print-openapi > openapi.json

# paquetes compartidos
pnpm --filter @tvstream/shared generate
```

`packages/shared` exporta:

- `paths` y `components` generados desde OpenAPI.
- Tipos del protocolo WebSocket (`Command`, `State`, `Envelope`).
- Helpers de validación con Zod para los mensajes entrantes.
