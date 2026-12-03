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
- [Interfaz](docs/ui.md) — principios de diseño, tipografía, densidad y navegación.
- [Servidor](docs/servidor.md) — módulos, escaneo, metadatos y streaming.
- [Cliente](docs/cliente.md) — Electron, mpv y modo kiosco.
- [Control remoto](docs/control-remoto.md) — emparejamiento, control y Wake-on-LAN.
- [API](docs/api.md) — contrato REST y WebSocket.
- [Datos](docs/datos.md) — esquema SQLite y caché.
- [Despliegue](docs/despliegue.md) — Ubuntu, Xorg, systemd, polkit y WOL.
- [Roadmap](docs/roadmap.md) — fases, estimaciones y riesgos.

## Estado

- **Fase 1 (servidor) implementada:** escaneo con `ffprobe`, SQLite, API REST, streaming con `Range`, emparejamiento por token y progreso de reproducción.
- **Fase 2 (cliente) implementada:** Electron + React a pantalla completa, biblioteca, detalle, emparejamiento por QR, reproducción con mpv, subtítulos externos y reanudación de progreso. En macOS se usa el modo de ventana propia de mpv; el modo incrustado `--wid` está implementado y pendiente de validar en Ubuntu + Xorg.
- **Fase 3 (metadatos) implementada:** cliente TMDB con caché SQLite, matching con umbral y revisión manual, carátulas/fondos/stills en WebP, `PATCH` de medios y series y pantalla «Revisar metadatos» en Ajustes. Sin API key o sin Internet el catálogo conserva los títulos y placeholders locales.
- **Pendiente:** validar el porcentaje de aciertos con una biblioteca real y una API key de TMDB, mando Android y WebSocket de control (Fase 4), y empaquetado kiosco (Fase 5).
- La validación de hardware (mpv `--wid` y Wake-on-LAN) sigue siendo la Fase 0 y requiere el mini PC. Ver [roadmap](docs/roadmap.md) y [cliente](docs/cliente.md).

## Arranque en desarrollo

Requisitos: Go 1.26+, Node 22+, pnpm, ffmpeg/ffprobe y mpv. `pnpm install` descarga el binario de Electron mediante el `postinstall` del cliente.

```sh
pnpm install                    # dependencias de todos los workspaces
make dev-server                 # servidor en http://localhost:8080
make dev-client                 # cliente Electron a pantalla completa
make build-client               # compila main, preload y renderer
make scan                       # lanza un escaneo de la biblioteca
make openapi && pnpm gen:api    # regenera OpenAPI y tipos TypeScript
make test-server                # tests de Go
pnpm typecheck                  # TypeScript de todos los paquetes
```

En macOS, el cliente y mpv abren sus propias ventanas. Para depurar sin kiosco:

```sh
TVSTREAM_CLIENT_WINDOWED=1 make dev-client
```

La configuración de desarrollo está en `apps/server/config.dev.yaml` y apunta a `dev-media/`. Crea enlaces a tus archivos:

```sh
mkdir -p dev-media/movies dev-media/series
ln -sf "/ruta/a/pelicula.mkv" "dev-media/movies/Pelicula (2020).mkv"
```

`dev-media/`, `.data/`, `openapi.json` y los tipos generados están en `.gitignore`. El mando Android todavía no existe; el cliente ya deja preparado el hub de control para la Fase 4.
