# TV-Stream

Plataforma de streaming casera para un mini PC conectado al televisor. Servidor, cliente y mando remoto viven en el mismo repositorio y comparten un único contrato de API.

## Las tres piezas

| Pieza | Dónde corre | Qué hace |
|---|---|---|
| **Servidor** | Mini PC (servicio systemd) | Escanea la biblioteca, obtiene metadatos de TMDB y sirve vídeo por HTTP con soporte de `Range`. |
| **Cliente** | Mini PC, pantalla completa (Electron + mpv) | Explorador de biblioteca y reproducción. Reproduce cualquier formato sin conversión. |
| **Mando** | Android (Expo / React Native) | Se vincula por QR, navega la biblioteca, controla la reproducción y enciende o apaga el mini PC. |

## Stack

| Capa | Tecnología |
|---|---|
| Servidor | Go 1.26 · chi · huma · SQLite (modernc) · ffprobe |
| Cliente | Electron · React · TypeScript · Vite · mpv (`--wid` + IPC) |
| Mando | Expo · React Native · `react-native-udp` (Wake-on-LAN) |
| Contrato | OpenAPI generado por el servidor → tipos TypeScript compartidos |
| Control | WebSocket para comandos y estado · REST para la biblioteca |

## Cómo encaja

```
Mini PC (Ubuntu + Xorg)
┌──────────────────────────────────────────────┐
│  Cliente (Electron + mpv)  ⇄  Servidor (Go)  │
└───────────────────────┬──────────────────────┘
                        │ HDMI
                     Televisor
                        ▲
                        │ LAN
                 Mando Android
```

El cliente y el servidor comparten máquina, así que la reproducción va por `localhost` y **no hay transcodificación** en el camino principal: mpv decodifica directamente.

## Documentación

- [Arquitectura](docs/arquitectura.md) — piezas, decisiones y flujos.
- [Servidor](docs/servidor.md) — módulos, escaneo, metadatos y streaming.
- [Cliente](docs/cliente.md) — Electron, mpv y modo kiosco.
- [Control remoto](docs/control-remoto.md) — emparejamiento, control y Wake-on-LAN.
- [API](docs/api.md) — contrato REST y WebSocket.
- [Datos](docs/datos.md) — esquema SQLite y caché.
- [Despliegue](docs/despliegue.md) — Ubuntu, Xorg, systemd, polkit y WOL.
- [Roadmap](docs/roadmap.md) — fases, estimaciones y riesgos.

## Estado

Diseño cerrado. La implementación empieza por la **Fase 0**: validar mpv `--wid` y Wake-on-LAN en el hardware real antes de construir el resto. Ver [roadmap](docs/roadmap.md).

## Arranque rápido (cuando exista código)

```sh
make dev-server   # servidor en http://localhost:8080
make dev-client   # cliente Electron en modo desarrollo
make dev-remote   # mando Expo (dev build)
```

Requisitos: Go 1.26+, Node 22+, pnpm 9+, ffmpeg/ffprobe y mpv.
