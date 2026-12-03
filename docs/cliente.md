# Cliente

Aplicación de escritorio que ocupa la pantalla del televisor: explorador de biblioteca y reproductor. Se ejecuta en el mismo mini PC que el servidor.

## Stack

- **Electron** (ventana a pantalla completa, kiosco, acceso a procesos).
- **React + TypeScript + Vite** (`electron-vite`) para la interfaz.
- **Tailwind CSS**, **TanStack Query** (REST) y **Zustand** (estado local).
- **mpv** empotrado con `--wid` y controlado por JSON IPC.
- **electron-builder** para empaquetar `.deb`.

## Estructura

```
apps/client/
├── src/
│   ├── main/
│   │   ├── index.ts         # ventana, ciclo de vida, kiosco
│   │   ├── server.ts        # REST + WebSocket contra el servidor
│   │   ├── mpv.ts           # spawn, IPC, eventos, ciclo de reproducción
│   │   └── bootstrap.ts     # token local y arranque
│   ├── preload/
│   │   └── index.ts         # puente seguro renderer ↔ main
│   └── renderer/
│       ├── screens/         # Inicio, Películas, Series, Detalle, Ajustes, Emparejar
│       ├── components/      # carruseles, tarjetas, barra de estado
│       └── lib/             # cliente API tipado, hooks
└── electron-builder.yml
```

## Proceso principal

Responsabilidades:

- Crear una `BrowserWindow` `fullscreen`, `frame: false`, `kiosk: true`.
- Conectar al servidor por REST y mantener el WebSocket de control.
- Gestionar el ciclo de vida de mpv.
- Obtener el token local de cliente en el primer arranque (`POST /clients/bootstrap`, solo desde `127.0.0.1`) y guardarlo en `userData`.
- Aplicar los comandos de navegación (`up`, `down`, `left`, `right`, `select`, `back`, `home`) sobre el renderer.

## Interfaz

| Pantalla | Contenido |
|---|---|
| Inicio | Continuar viendo, añadidos recientes, acceso a Películas y Series. |
| Películas | Rejilla con carátulas, búsqueda y orden. |
| Series | Rejilla de series y detalle con temporadas y episodios. |
| Detalle | Sinopsis, reparto, pistas de audio/subtítulos y botón Reproducir. |
| Reproduciendo | Cubierta por mpv; el estado se refleja en el móvil y en el OSC. |
| Emparejar | QR de vinculación y datos de red del equipo. |
| Ajustes | Dirección del servidor, diagnóstico de mpv, versión y logs. |

La UI no necesita ser compleja: el mando principal es el móvil. El televisor muestra la biblioteca y el vídeo.

## mpv

### Argumentos

```sh
mpv \
  --no-config \
  --wid=<id-ventana-x11> \
  --input-ipc-server=$XDG_RUNTIME_DIR/tvstream/mpv.sock \
  --vo=gpu --gpu-context=x11egl \
  --hwdec=auto \
  --osc=yes \
  --sub-auto=no \
  --cache=yes --cache-secs=30 \
  --really-quiet \
  <url-del-stream>
```

- `--wid` incrusta el vídeo en la ventana de Electron. Solo está implementado en X11/win32; en Wayland no funciona.
- `WAYLAND_DISPLAY` se elimina del entorno del proceso hijo y Electron se lanza con `--ozone-platform=x11` cuando la sesión es Wayland (XWayland).
- `--sub-auto=no`: los subtítulos externos se añaden explícitamente con `--sub-file` a partir de la API.
- `--hwdec=auto` deja que mpv elija VAAPI/VDPAU.

### Ciclo de reproducción

1. El renderer pide reproducir un `mediaId`.
2. `main` obtiene la URL de stream y consulta el progreso.
3. Lanza mpv con `--wid` y `--start` si procede.
4. Se suscribe a los eventos IPC y reenvía posición, duración, pausa, volumen y pistas al servidor.
5. Al terminar o al recibir `stop`, mata el proceso y destruye la ventana hija; la UI vuelve a estar visible.

Se opta por **un proceso mpv por reproducción** (arranque ~200 ms) en lugar de un proceso persistente: simplifica el ciclo de vida y evita ventanas huérfanas. Si el arranque resultara perceptible, se puede pasar a `--idle=yes` con `loadfile` por IPC.

### Eventos IPC relevantes

`time-pos`, `duration`, `pause`, `volume`, `mute`, `aid`, `sid`, `eof-reached`, `idle-active`, `file-loaded`.

Se envía el progreso al servidor cada **5 segundos** y al pausar, parar o cerrar.

### Incrustación y fallback

Si `--wid` no produce imagen (por ejemplo, sesión Wayland nativa), el cliente arranca mpv en ventana fullscreen propia y oculta la de Electron. La experiencia no cambia porque el mando es el móvil; solo se pierde el OSC dentro de la app.

## Navegación y teclado

El renderer implementa un foco navegable con las flechas, `Enter` y `Escape`. Las mismas acciones llegan por WebSocket desde el móvil, así que el mando funciona como un d-pad clásico además del acceso directo a la biblioteca.

## Kiosco y arranque

- Autologin del usuario `tv` en GDM con sesión **Xorg**.
- El cliente arranca como servicio de usuario systemd vinculado a la sesión gráfica.
- Sin salvapantallas, sin bloqueo y sin suspensión (ver [despliegue.md](despliegue.md)).
- Al cerrarse inesperadamente, systemd lo reinicia.

## Manejo de errores

| Caso | Comportamiento |
|---|---|
| Servidor no disponible al arrancar | Pantalla de reintento con backoff y botón de diagnóstico. |
| Stream cortado | mpv emite `end-file`; se muestra error y se ofrece reintentar desde la posición guardada. |
| Archivo eliminado | El servidor responde 410; el cliente marca el título como no disponible. |
| Sin TMDB | Se muestra el título del archivo y la carátula por defecto. |
