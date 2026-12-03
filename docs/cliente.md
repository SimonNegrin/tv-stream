# Cliente

Aplicación de escritorio que ocupa la pantalla del televisor: explorador de biblioteca y reproductor. Se ejecuta en el mismo mini PC que el servidor.

> La interfaz sigue las reglas comunes de [docs/ui.md](ui.md): minimalismo, lectura cómoda a distancia, una acción principal por pantalla y scroll/paginación antes que comprimir contenido.

> **Estado (Fases 2 y 3):** implementado en `apps/client`. Biblioteca, detalle, emparejamiento, progreso, metadatos TMDB y reproducción con mpv funcionan en macOS con el modo de ventana propia. El modo incrustado (`--wid`) está implementado y aislado, pero requiere validarse en el mini PC con Ubuntu + Xorg.

## Stack

- **Electron** (ventana a pantalla completa, kiosco, sin marco).
- **React + TypeScript + Vite** (`electron-vite`).
- **Tailwind CSS 4**, **TanStack Query** (REST) y **Zustand** (estado local).
- **mpv** controlado por JSON IPC sobre socket Unix.
- **electron-builder** para el futuro paquete `.deb`.

## Estructura

```
apps/client/
├── electron.vite.config.ts
├── electron-builder.yml
└── src/
    ├── main/
    │   ├── index.ts       # ventana, ciclo de vida, kiosco, IPC y atajos
    │   ├── api.ts         # cliente REST tipado y bootstrap del token
    │   ├── settings.ts    # configuración persistida y clientId
    │   ├── mpv.ts         # spawn, JSON IPC, propiedades y diagnóstico
    │   ├── playback.ts    # ciclo de reproducción y guardado de progreso
    │   └── control.ts     # hub de comandos para la Fase 4
    ├── preload/
    │   └── index.ts       # contextBridge tipado
    ├── shared/
    │   ├── contract.ts    # tipos REST/IPC compartidos por main, preload y renderer
    │   └── ipc.ts         # nombres de canales
    └── renderer/
        ├── screens/       # Inicio, Películas, Series, Detalle, Ajustes, Revisar, Emparejar
        ├── components/
        └── lib/           # queries, navegación, foco y formato
```

## Proceso principal

Responsabilidades:

- Crear una `BrowserWindow` `fullscreen`, `frame: false`, `kiosk: true` y `nodeIntegration: false`, `contextIsolation: true`, `sandbox: true`.
- Mantener el cliente REST contra el servidor configurable. El renderer **nunca** recibe el token: todas las llamadas pasan por IPC y se ejecutan en `main`.
- Persistir `clientId`, URL del servidor y token en `app.getPath('userData')/client.json` (permisos `0600`).
- Obtener un token de cliente en el primer arranque con `POST /api/v1/clients/bootstrap` (solo loopback). El token se reutiliza si el servidor activa `auth.enabled`.
- Gestionar el ciclo de vida de mpv, el guardado de progreso y la restauración de la ventana de Electron.
- Exponer el módulo `control` con los comandos `play`, `pause`, `resume`, `toggle`, `stop`, `seek`, `volume.*`, `mute`, pistas y `nav.*`.

### Autenticación

- Si `auth.enabled` está desactivado (configuración de desarrollo), el cliente funciona sin token.
- Si está activado:
  - Las peticiones REST envían `Authorization: Bearer <token>`.
  - Las imágenes/carátulas cargadas por el renderer reciben el token mediante un listener de `webRequest` limitado al origen del servidor.
  - mpv recibe `--http-header-fields=Authorization: Bearer <token>`, que cubre también las URL de stream y de subtítulos externos.
- Si el servidor devuelve `401` y la URL es loopback, el cliente descarta el token, pide uno nuevo por bootstrap y reintenta una vez. En una URL LAN no se intenta bootstrap.

### IPC

El preload expone `window.tvstream` con métodos tipados y devuelve siempre `Result<T>`:

```ts
{ ok: true, data: T } | { ok: false, error: { code, message, status? } }
```

Canales principales: configuración, biblioteca, detalle, emparejamiento, reproducción, diagnóstico de mpv y eventos `playback:state` / `control:nav`.

## Interfaz

| Pantalla | Contenido |
|---|---|
| Inicio | Hero con el último añadido, «Continuar viendo», recientes y accesos. |
| Películas | Rejilla, búsqueda por título y orden local por título/año/duración. |
| Series | Rejilla de series y búsqueda. |
| Detalle de serie | Sinopsis, selector de temporadas y episodios con progreso. |
| Detalle de medio | Sinopsis, datos técnicos, pistas de audio/subtítulos, reanudar o empezar. |
| Emparejar | QR `tvstream://`, código de 6 dígitos, cuenta atrás y datos de red. |
| Ajustes | URL y prueba de conexión, diagnóstico de mpv, revisión de metadatos, versión, `clientId` y token. |
| Revisar metadatos | Lista de medios/series pendientes y editor de título, año y `tmdbId` con guardado por PATCH. |

La UI está en español y se navega con flechas, `Enter`, `Escape`/`Backspace` y `Home`. El foco se mueve geométricamente entre elementos `data-focusable`, por lo que funciona igual en rejillas que en listas. Los comandos `nav.*` del módulo de control reutilizan la misma lógica.

### Metadatos y revisión

- Las carátulas, fondos, stills de episodios, sinopsis, año, duración y valoración vienen del servidor. Si `posterUrl`/`backdropUrl`/`stillUrl` no existen o fallan, se mantiene el placeholder generado localmente.
- Ajustes muestra cuántos elementos están pendientes y abre la pantalla «Revisar metadatos».
- La pantalla de revisión lista medios y series con `matchStatus = review`; el editor permite corregir título, año y, en películas/series, `tmdbId`. Al guardar se invalida la caché de TanStack Query para refrescar biblioteca, detalle y revisión.
- Para episodios se corrige la serie; la API enriquece los episodios con nombre, sinopsis y still cuando TMDB responde.

## mpv

### Selección de modo

| Plataforma | Modo | Detalle |
|---|---|---|
| Linux + X11 (objetivo) | `embedded` | `--wid=<XID de la BrowserWindow>`, `--vo=gpu`, `--gpu-context=x11egl`. |
| macOS / fallback / sin `DISPLAY` | `windowed` | mpv abre su propia ventana `--fullscreen`; Electron se oculta al cargar el vídeo. |

- `TVSTREAM_MPV_MODE=embedded|windowed` fuerza el modo (útil para diagnóstico).
- En Wayland con `DISPLAY` disponible, Electron se lanza con `--ozone-platform=x11`; en modo incrustado se elimina `WAYLAND_DISPLAY` del entorno de mpv para que el handle sea un XID. En ventana propia se conserva Wayland.
- Si el proceso embebido falla antes de cargar, se reintenta automáticamente en ventana propia. La ausencia de imagen con `--wid` no se puede detectar por software; se validará en hardware y, si falla, basta con forzar `windowed`.
- La ventana de Electron se oculta solo en modo `windowed` y se vuelve a mostrar al parar, terminar o fallar.

### Argumentos

```sh
mpv \
  --no-config \
  --input-ipc-server=<userData|XDG_RUNTIME_DIR>/tvstream/mpv-<pid>.sock \
  --no-terminal --really-quiet \
  --hwdec=auto --osc=yes --sub-auto=no \
  --cache=yes --cache-secs=30 \
  --alang=spa,es,eng --slang=spa,es,eng \
  --keep-open=no --idle=no --force-window=yes \
  [--wid=<handle> --vo=gpu --gpu-context=x11egl | --fullscreen --no-border] \
  [--start=<segundos>] \
  [--sub-file=<url absoluta>]... \
  [--http-header-fields=Authorization: Bearer <token>] \
  <streamUrl>
```

No se usa `--focus-on-open` porque mpv 0.42 lo eliminó; el foco al abrir es el comportamiento por defecto.

### Ciclo de reproducción

1. El renderer pide reproducir un `mediaId`.
2. `main` consulta `GET /media/{id}` (incluye `progress`, `audio[]` y `subtitles[]`).
3. Hace un `HEAD` al stream para detectar archivos eliminados (`404`/`410`).
4. Lanza un proceso mpv por reproducción con `--start` si hay progreso no visto.
5. Se conecta al socket IPC y observa `time-pos`, `duration`, `pause`, `volume`, `mute`, `aid`, `sid`, `eof-reached`.
6. Guarda el progreso cada 5 s, al pausar, al parar, al llegar al final y al cerrarse mpv.
7. Al terminar o parar, mata el proceso, limpia el socket y muestra la biblioteca.

Al llegar al 95 %, el servidor marca el título como visto y deja de aparecer en «Continuar viendo».

### Subtítulos

- Los subtítulos sidecar que devuelve la API se añaden explícitamente con `--sub-file=<URL absoluta>`.
- `--sub-auto=no` evita que mpv cargue archivos no indexados.
- Los subtítulos integrados los gestiona mpv; `--alang`/`--slang` priorizan español e inglés. Las pistas se listan en la ficha del medio con su índice de ffprobe.
- Con autenticación activa, el token viaja en `--http-header-fields`, así que también autoriza la descarga del `.srt`.

### Atajos durante la reproducción

- En modo `windowed`, los controles propios de mpv (OSC, `espacio`, flechas, `q`) son la vía principal.
- En modo `embedded` y en la ventana de Electron: `espacio`/`k` pausa, `←`/`→` ±10 s, `Esc`/`q` detiene.
- La UI superpuesta muestra controles equivalentes si la ventana de Electron es visible.

## Emparejamiento

1. El renderer pide un código mediante IPC.
2. `main` llama a `POST /api/v1/pairing/code` con `{ "clientId": "<persistido>" }`.
3. La pantalla pinta un QR con:

```text
tvstream://pair?v=1&u=<serverUrl>&c=<code>&d=<clientId>
```

Los valores de `u` y `d` se codifican con `URLSearchParams` para que el QR sea un URI válido; un lector Android obtiene los parámetros ya decodificados. El `clientId` nunca cambia entre arranques. El código caduca a los 5 minutos y se puede regenerar manualmente.

## Módulo de control (Fase 4)

`src/main/control.ts` define:

- `ControlHub`: recibe comandos tipados del protocolo compartido (`packages/shared/src/protocol.ts`), los traduce a operaciones de reproducción/navegación y publica el estado.
- `ControlTransport`: interfaz con `start(dispatch)`, `sendState(state)` y `close()`. En la Fase 4 la implementará el WebSocket `/api/v1/ws/client`.
- Por ahora no se abre ninguna conexión WebSocket: el hub funciona sin transporte. Los eventos de navegación se reenvían al renderer por `control:nav`, de modo que conectar el transporte no requerirá tocar la UI.

## Configuración y diagnóstico

Variables de entorno útiles en desarrollo:

| Variable | Efecto |
|---|---|
| `TVSTREAM_SERVER_URL` | URL inicial si aún no hay configuración guardada. |
| `TVSTREAM_MPV_BIN` | Ruta o nombre del binario mpv (por defecto `mpv`). |
| `TVSTREAM_MPV_MODE` | Fuerza `embedded` o `windowed`. |
| `TVSTREAM_CLIENT_WINDOWED=1` | Abre Electron en ventana normal, sin kiosco, para depurar. |
| `TVSTREAM_CLIENT_DEBUG_PORT` | Activa el puerto de depuración remota de Chromium. |
| `TVSTREAM_CLIENT_DEVTOOLS=1` | Abre DevTools al arrancar. |

La pantalla de Ajustes muestra la versión del cliente, la plataforma, el modo y la versión de mpv, el estado del servidor y el `clientId`.

## Manejo de errores

| Caso | Comportamiento |
|---|---|
| Servidor no disponible | Pantalla de conexión con reintento manual y automático cada 15 s, además de acceso a Ajustes. |
| Stream cortado o mpv cerrado con error | Se restaura la ventana, se guarda el progreso y se muestra un aviso con la causa. |
| mpv cerrado con `q` o ventana cerrada | Se considera una parada normal: se guarda el progreso y se vuelve a la biblioteca. |
| Archivo eliminado | La ficha marca el título como no disponible; el `HEAD` previo al stream evita lanzar mpv con un 404/410. |
| Token inválido | Bootstrap automático si el servidor es loopback; si no, aviso de autenticación. |
| Sin TMDB o sin imágenes | Se muestra el título del archivo y los placeholders locales, sin errores bloqueantes. |

## Decisiones que difieren del diseño inicial

- **El renderer no habla REST directamente.** Se usa un puente IPC tipado para mantener el token fuera del contexto web y evitar CORS. TanStack Query sigue gestionando caché y estados de carga.
- **El token se obtiene automáticamente** mediante bootstrap loopback, no solo en el primer arranque manual. Esto prepara el cliente para activar `auth.enabled` sin cambios.
- **El canal de control no tiene transporte todavía.** Se implementó el hub y la interfaz de transporte; no se añadió el hub WebSocket del servidor (Fase 4).
- **El fallback no oculta Electron hasta que mpv carga el archivo**, para que un fallo de arranque no deje al usuario sin interfaz.
- **El QR codifica los parámetros** con `URLSearchParams` en lugar de concatenarlos sin escapar.
- **Se añadió un `HEAD` de comprobación del stream** antes de lanzar mpv para convertir archivos eliminados en un mensaje claro.
- **`T1 E1` y los nombres de pistas** se derivan de la API. Desde la Fase 3 las carátulas, fondos y stills vienen de TMDB; los placeholders generados se conservan como respaldo.

## Desarrollo

```sh
pnpm install                     # descarga Electron (postinstall)
make dev-server                  # servidor en :8080
make dev-client                  # cliente Electron
make build-client                # compila main, preload y renderer
pnpm typecheck                   # typecheck de todos los paquetes
```

`pnpm --filter @tvstream/client dev` es equivalente a `make dev-client`.

### Verificado en macOS (3 dic 2026)

- Biblioteca, búsqueda, detalle y series cargan desde el servidor.
- Pleasantville (1998) se reproduce en ventana mpv a pantalla completa.
- Pausa, seek absoluto/relativo y stop funcionan por IPC.
- El progreso se guarda cada 5 s y al parar; «Continuar viendo» y la reanudación con `--start` funcionan.
- El `.srt` sidecar se indexa y mpv lo descarga con `--sub-file`.
- El cierre inesperado de mpv muestra el aviso y restaura Electron.
- El QR se genera con el `clientId` persistido.
- Con `TVSTREAM_AUTH_ENABLED=true`, REST, imágenes, stream y subtítulos usan el token.
- La pantalla de revisión, el PATCH manual y los tipos generados compilan con `pnpm typecheck` y `pnpm build`.

### Pendiente de validación en hardware

- `--wid` dentro de la `BrowserWindow` en Ubuntu + Xorg (Fase 0/5).
- Ausencia de tearing y selección de `hwdec` en la iGPU del mini PC.
- Arranque kiosco como servicio systemd.
