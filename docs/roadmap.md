# Roadmap

Plan por fases para construir la plataforma desde cero. Cada fase termina con un criterio de aceptación verificable.

## Resumen

| Fase | Contenido | Estimación |
|---|---|---|
| 0 | Spike de riesgos: mpv `--wid`, WOL y apagado en hardware real | 1–2 días |
| 1 | Servidor: escaneo, SQLite, REST y streaming | 3–5 días |
| 2 | Cliente: Electron, biblioteca y reproducción | 5–8 días |
| 3 | Metadatos: TMDB, carátulas y series | 3–5 días |
| 4 | Mando: QR, WebSocket, control y energía | 6–8 días |
| 5 | HTPC: kiosco, servicios, polkit y backups | 2–3 días |
| 6 | Extras: reanudar, búsqueda, conversión opcional | variable |

**MVP funcional al terminar la Fase 5: ~4–6 semanas a tiempo parcial.**

---

## Fase 0 · Spike de riesgos

Objetivo: validar las dos incógnitas que pueden invalidar el diseño **antes** de escribir la aplicación.

Tareas:

1. Instalar Ubuntu 24.04 con sesión Xorg en el mini PC.
2. Crear una app Electron mínima que abra una `BrowserWindow` y lance `mpv --wid=<handle>` con un vídeo de prueba.
3. Verificar reproducción, decodificación por hardware y ausencia de tearing.
4. Crear un APK mínimo que envíe un magic packet y probarlo con el equipo **apagado desde S5**.
5. Implementar un endpoint trivial de apagado y probarlo con polkit.

Criterios de aceptación:

- [ ] El vídeo se ve dentro de la ventana de Electron, no en una ventana aparte.
- [ ] `ffprobe`/mpv reportan `hwdec` activo en un MKV HEVC.
- [ ] El mini PC despierta desde apagado con el móvil en la misma Wi-Fi.
- [ ] El apagado funciona sin contraseña desde el servicio.

Si el punto 1 falla en Wayland, se mantiene Xorg. Si falla el WOL, se revisan BIOS, `ethtool` y el router antes de seguir.

---

## Fase 1 · Servidor

Tareas:

- Configuración YAML + validación.
- Esquema SQLite y migraciones goose.
- Escaneo de carpetas, `ffprobe` y parseo de nombres.
- API REST de biblioteca y medios (huma + chi).
- Streaming con `http.ServeContent` y subtítulos sidecar.
- Autenticación por token, bootstrap del cliente y emparejamiento.
- Logs y `/health`.

Criterios de aceptación:

- [ ] Escanear una carpeta de prueba deja películas y episodios correctamente identificados.
- [ ] Reproducir un MKV desde VLC o `mpv` usando la URL del stream funciona con seek.
- [ ] `GET /openapi.json` es válido y genera tipos TypeScript.
- [ ] Un token inválido recibe 401 y uno revocado deja de funcionar.

---

## Fase 2 · Cliente

> **Implementada el 3 dic 2026.** Verificada en macOS con el fallback de ventana propia. El hub WebSocket del servidor sigue reservado para la Fase 4; el cliente ya expone el módulo `control` y la interfaz de transporte. Falta validar `--wid` en el mini PC con Ubuntu + Xorg.

Tareas:

- Ventana Electron fullscreen/kiosco y arranque.
- Cliente REST tipado y WebSocket de control.
- Gestor de mpv: spawn, IPC, eventos, posición y limpieza.
- Pantallas de biblioteca, detalle y ajustes.
- Emparejamiento: QR y datos de red.
- Manejo de errores y fallback sin `--wid`.

Criterios de aceptación:

- [x] Se navega la biblioteca con teclado y se reproduce cualquier formato.
- [x] Al parar, la UI reaparece sin ventanas huérfanas.
- [x] El progreso se guarda y se reanuda.
- [x] Cerrar mpv inesperadamente devuelve a la biblioteca con un mensaje.

Pendiente de hardware: incrustación `--wid` y decodificación por hardware en Ubuntu + Xorg.

---

## Fase 3 · Metadatos

> **Implementada el 3 dic 2026.** Incluye cliente TMDB con caché, matching de películas y series, imágenes WebP, revisión manual y pantalla en Ajustes. Queda validar el porcentaje de aciertos con una biblioteca real y una API key.

Tareas:

- Cliente TMDB con caché y rate limit.
- Matching de películas y series con puntuación y umbral.
- Descarga y conversión de carátulas/fondos a WebP.
- Corrección manual (`PATCH /media/{id}` y `/library/series/{id}`).
- Vista de «revisar» en ajustes.

Criterios de aceptación:

- [ ] Una biblioteca real supera el 90 % de aciertos automáticos (pendiente de API key y biblioteca real).
- [x] Los fallos se pueden corregir manualmente y persisten.
- [x] Sin Internet, el catálogo sigue funcionando con títulos de archivo.

---

## Fase 4 · Mando

Tareas:

- App Expo con dev build y `react-native-udp`.
- Escaneo de QR y almacenamiento seguro del token.
- Conexión WebSocket con reconexión y health check.
- Biblioteca, detalle y reproductor con estado en vivo.
- d-pad y comandos de reproducción.
- Wake-on-LAN y apagado/reinicio.
- Modo «PC apagado».

Criterios de aceptación:

- [ ] Emparejar tarda menos de 15 s desde el escaneo.
- [ ] Los comandos se reflejan en la TV en menos de 200 ms en LAN.
- [ ] Reconectar tras perder la Wi-Fi no requiere reemparejar.
- [ ] El botón de encendido funciona con el PC apagado.
- [ ] Revocar el token en el servidor expulsa al móvil.

---

## Fase 5 · HTPC

Tareas:

- Autologin, sesión Xorg y kiosco.
- Servicios systemd (servidor y cliente) con reinicio.
- Regla polkit y WOL persistente.
- Sin suspensión, bloqueo ni salvapantallas.
- Reserva DHCP y firewall.
- Backup diario de SQLite.
- Empaquetado `.deb` y checklist de despliegue.

Criterios de aceptación:

- [ ] Encender el equipo lleva directo a la UI, sin login ni escritorio visible.
- [ ] Apagar y encender desde el móvil funciona de principio a fin.
- [ ] El equipo aguanta 72 h sin suspensión ni fugas de memoria.
- [ ] El backup diario se genera y se puede restaurar.

---

## Fase 6 · Extras

Prioridad sugerida:

1. «Continuar viendo» y marcado de visto.
2. Búsqueda FTS5 y filtros por género/año.
3. Subtítulos externos automáticos y selección de pista desde el móvil.
4. Conversión opcional de archivos problemáticos con ffmpeg.
5. Perfiles o control parental.
6. Acceso remoto con Tailscale.
7. Transcodificación/HLS para ver en el móvil.

---

## Riesgos

| Riesgo | Nivel | Mitigación |
|---|---|---|
| `--wid` no incrusta en el hardware real | Alto | Fase 0; si falla, Xorg o `electron-libmpv`; último recurso: mpv en ventana propia |
| WOL no despierta desde S5 | Medio | BIOS (ErP off), `ethtool wol g`, `.link`/NetworkManager, prueba real de apagado |
| Router bloquea broadcast | Medio | Desactivar aislamiento de clientes; enviar a broadcast de subred |
| Matching TMDB erróneo | Medio | Umbral de confianza, estado `review` y corrección manual |
| Suspensión o bloqueo inesperados | Medio | `mask` de targets, ajustes de GNOME y verificación en Fase 5 |
| Tearing en X11 | Bajo | `--vo=gpu` con vsync; ajustar compositor |
| Pérdida de progreso por corte de luz | Bajo | Guardado cada 5 s y al pausar/parar |
| Dependencia de TMDB | Bajo | Caché local y títulos de archivo como respaldo |

## Definition of done

Una fase se considera terminada cuando:

- Compila y pasa los tests (`go test`, `pnpm test`, `pnpm typecheck`).
- Está documentada en `docs/` y la UI cumple la [guía de interfaz](ui.md).
- Se ha probado en el mini PC real, no solo en el portátil de desarrollo.
- Los criterios de aceptación de la fase están marcados.
