# Arquitectura

## Contexto

Un mini PC con Ubuntu 24.04 conectado por HDMI a un televisor 1080p SDR. El mismo equipo ejecuta el servidor y el cliente. El mando es un Android en la misma red local.

Restricciones que definen el diseño:

- **Una sola máquina** para servidor y cliente → no hace falta transcodificar para el reproductor principal.
- **Solo LAN** → sin TLS obligatorio ni exposición a Internet; autenticación por token y emparejamiento.
- **1080p SDR** → cualquier iGPU moderna sirve; mpv decodifica por hardware.
- **mpv `--wid` solo funciona en X11** → el HTPC arranca en sesión Xorg.

## Piezas

```
┌──────────────────────────── MINI PC (Ubuntu 24.04 · Xorg) ────────────────────────────┐
│                                                                                       │
│   ┌──────────────────────────┐        HTTP / WS (localhost)      ┌──────────────────┐  │
│   │        CLIENTE           │ ◀───────────────────────────────▶ │     SERVIDOR     │  │
│   │  Electron · React        │                                   │  Go · SQLite     │  │
│   │  mpv embebido (--wid)    │                                   │  ffprobe · TMDB  │  │
│   └────────────┬─────────────┘                                   └────────▲─────────┘  │
│                │ HDMI                                                      │            │
└────────────────┼───────────────────────────────────────────────────────────┼────────────┘
                 ▼                                                           │
              Televisor                                    LAN (Wi-Fi/Ethernet)
                                                                             │
                                                        ┌────────────────────┴──────────┐
                                                        │      MANDO (Android)          │
                                                        │  Expo · QR · WS · UDP (WOL)   │
                                                        └───────────────────────────────┘
```

## Decisiones

### ADR-01 · Reproducción con mpv embebido, no con `<video>`

- **Contexto:** biblioteca con MKV, HEVC, audio DTS/AC3 y subtítulos ASS.
- **Decisión:** mpv empotrado en la ventana de Electron mediante `--wid` e IPC JSON.
- **Consecuencias:** se reproduce todo sin conversión y con decodificación por hardware. A cambio, el cliente exige X11 y no se pueden superponer controles HTML sobre el vídeo sin trabajo extra (se usa el OSC de mpv y el móvil).

### ADR-02 · Sin transcodificación en el camino principal

- **Contexto:** servidor y cliente están en la misma máquina.
- **Decisión:** el servidor sirve el archivo tal cual por HTTP con `Range`; mpv lo decodifica.
- **Consecuencias:** cero CPU extra, seek exacto y arranque inmediato. No hay HLS ni segmentación. La transcodificación queda como extensión opcional para otros dispositivos.

### ADR-03 · Servidor en Go con SQLite embebida

- **Contexto:** servicio 24/7 en un mini PC modesto.
- **Decisión:** un único binario Go, SQLite sin CGO (`modernc.org/sqlite`) y migraciones SQL embebidas con un runner propio.
- **Consecuencias:** despliegue trivial, sin servidor de base de datos, backup de un archivo. SQLite limita a un escritor simultáneo, suficiente para este uso.

### ADR-04 · Electron en lugar de navegador

- **Contexto:** se necesita lanzar y controlar mpv y arrancar a pantalla completa.
- **Decisión:** Electron + React.
- **Consecuencias:** acceso a procesos nativos, empaquetado `.deb`, kiosco fiable. Coste: ~150 MB de RAM y un runtime que mantener.

### ADR-05 · X11 en lugar de Wayland

- **Contexto:** `--wid` no está implementado en Wayland y no se prevé que lo esté.
- **Decisión:** Ubuntu 24.04 con sesión Xorg (o Electron forzado a XWayland).
- **Consecuencias:** incrustación fiable. Se renuncia a las ventajas de Wayland (HDR, escalado fraccional), irrelevantes para 1080p SDR.

### ADR-06 · WebSocket retransmitido por el servidor

- **Contexto:** el mando debe controlar al cliente y conocer su estado en vivo.
- **Decisión:** cliente y mando abren un WebSocket contra el servidor; este enruta por `clientId`.
- **Consecuencias:** una sola fuente de verdad, estado persistente y reconexión sencilla. Si el servidor cae, no hay control (el vídeo ya iniciado sigue reproduciéndose en mpv).

### ADR-07 · OpenAPI como contrato único

- **Contexto:** tres componentes en dos lenguajes.
- **Decisión:** el servidor genera OpenAPI 3.1 con huma; los tipos TypeScript se generan con `openapi-typescript`.
- **Consecuencias:** cambios de API rompen la compilación de los clientes en vez de fallar en runtime.

### ADR-08 · Emparejamiento por QR con token por dispositivo

- **Contexto:** LAN doméstica, usuario único.
- **Decisión:** el cliente pide un código efímero, lo pinta en un QR y el móvil lo canjea por un token propio (guardado hasheado en SQLite).
- **Consecuencias:** revocación individual y sin contraseñas. El código caduca en 5 minutos y el endpoint está limitado por rate limit.

### ADR-09 · Wake-on-LAN desde el móvil; apagado por polkit

- **Contexto:** el servidor no puede encenderse a sí mismo.
- **Decisión:** el móvil envía el magic packet por UDP; el apagado se ejecuta en el servidor vía `systemctl poweroff` con una regla polkit.
- **Consecuencias:** sin coste ni hardware extra. Requiere BIOS y NIC configuradas y una reserva DHCP.

### ADR-10 · Una sola ventana; mpv se dibuja encima

- **Contexto:** evitar la fragilidad de ventanas transparentes superpuestas.
- **Decisión:** una `BrowserWindow` a pantalla completa. Al reproducir, mpv crea una ventana hija X11 que cubre la UI; al parar, se destruye y reaparece la biblioteca.
- **Consecuencias:** implementación simple y robusta. Durante la reproducción los controles son el OSC de mpv y el móvil.

## Flujos

### Emparejamiento

1. El cliente solicita `POST /api/v1/pairing/code` y recibe un código de 6 dígitos (5 min de validez).
2. El cliente muestra el QR con `tvstream://pair?v=1&u=<url>&c=<code>&d=<clientId>`.
3. El móvil escanea, llama a `POST /api/v1/pair` y recibe `token`, `serverId` y `clientId`.
4. El móvil guarda además `mac` y `broadcast` (obtenidos de `GET /system/info`) para el Wake-on-LAN.
5. El móvil abre `WS /ws/remote`; el servidor lo asocia al `clientId`.

### Reproducción

1. El móvil envía `play` con `mediaId` por WebSocket.
2. El servidor retransmite el comando al cliente.
3. El cliente resuelve `http://127.0.0.1:8080/api/v1/media/<id>/stream` y lanza mpv con `--wid` e IPC.
4. mpv emite cambios de posición; el cliente los reenvía al servidor.
5. El servidor persiste el progreso y difunde el estado a los mandos conectados.

### Reanudar

1. El cliente consulta `GET /media/{id}` (incluye `progress`).
2. Si hay progreso y no está visto, arranca mpv con `--start=<segundos>`.

### Apagado

1. El móvil llama a `POST /api/v1/system/shutdown`.
2. El servidor avisa al cliente, que muestra «Apagando…».
3. A los 2 segundos el servidor ejecuta `systemctl poweroff`.

### Encendido

1. Si el health check falla, el móvil muestra el modo «PC apagado».
2. El botón de encendido envía el magic packet a `255.255.255.255:9` y al broadcast de subred, repetido 3–5 veces.
3. El móvil sondea el servidor hasta que responde y vuelve al modo normal.

## Puertos y sockets

| Recurso | Uso |
|---|---|
| TCP 8080 | HTTP + WebSocket (LAN y localhost) |
| UDP 9 (saliente) | Magic packet de Wake-on-LAN |
| Unix socket | IPC de mpv (`$XDG_RUNTIME_DIR/tvstream/mpv.sock`) |

## Modos de fallo

| Situación | Comportamiento |
|---|---|
| Servidor caído con el cliente abierto | El cliente muestra error y reintenta con backoff. |
| mpv no consigue incrustarse | Fallback: mpv en ventana fullscreen propia y Electron oculto. |
| Red local caída | El mando no controla, pero puede enviar WOL si vuelve la Wi-Fi. |
| TMDB no responde | Se usa el título del archivo y `match_status = review`. |
| Corte de luz | El progreso se guarda cada 5 s; se pierde como mucho ese intervalo. |

## No objetivos del MVP

- Acceso desde fuera de la LAN.
- Transcodificación y HLS.
- Varios usuarios o perfiles.
- Reproducción en el móvil u otros dispositivos.
- TV en directo, grabaciones o DRM.
