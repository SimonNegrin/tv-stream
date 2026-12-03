# Control remoto

Aplicación Android que se vincula al cliente por QR y permite navegar la biblioteca, controlar la reproducción y encender o apagar el mini PC.

> La app debe seguir las reglas comunes de [docs/ui.md](ui.md), con tipografía algo mayor de lo habitual, zonas táctiles de 48 dp y scroll antes que apretar contenido.

## Stack

- **Expo (React Native) + TypeScript**.
- **expo-router** para navegación.
- **TanStack Query** para REST y **WebSocket** nativo para el control en vivo.
- **expo-camera** para leer el QR.
- **react-native-udp** para enviar magic packets.
- **expo-secure-store** para el token.
- Distribución como **APK** (build local o EAS).

## Estructura

```
apps/remote/
├── app/
│   ├── (tabs)/index.tsx      # biblioteca
│   ├── (tabs)/remote.tsx     # mando
│   ├── (tabs)/power.tsx      # energía
│   ├── pair.tsx              # escáner QR
│   └── media/[id].tsx        # detalle
├── src/
│   ├── api/                  # cliente REST tipado
│   ├── ws/                   # conexión, reconexión y protocolo
│   ├── wol/                  # magic packet
│   └── store/                # sesión, servidor y estado de reproducción
└── app.json / eas.json
```

## Pantallas

| Pantalla | Función |
|---|---|
| Emparejar | Escanear el QR del televisor o introducir la URL y el código a mano. |
| Biblioteca | Búsqueda, filtros y rejilla de películas y series. |
| Detalle | Sinopsis, pistas y botón Reproducir / Reanudar. |
| Mando | d-pad, play/pausa, seek ±10 s, volumen, mute, pista de audio y subtítulos. |
| Energía | Encender (WOL), apagar, reiniciar y estado del equipo. |
| Ajustes | Servidor vinculado, revocar dispositivo, versión. |

## Emparejamiento

El QR contiene:

```
tvstream://pair?v=1&u=http://192.168.1.20:8080&c=483920&d=cli_ab12
```

1. La app escanea y extrae `u` (URL), `c` (código) y `d` (cliente).
2. Llama a `POST /api/v1/pair` con `{ code, deviceName, kind: "remote" }`.
3. Recibe `{ token, serverId, clientId }` y lo guarda en SecureStore.
4. Consulta `GET /system/info` y guarda `mac` y `broadcast` para el Wake-on-LAN.
5. Abre el WebSocket y suscribe a los eventos del `clientId`.

El código caduca a los 5 minutos y solo se puede canjear una vez. La app permite reintentar con un código nuevo.

## Conexión

- URL base y token persistidos; el token identifica el dispositivo y se puede revocar desde el servidor.
- WebSocket `ws://<host>:8080/api/v1/ws/remote`.
- Reconexión con backoff exponencial (1 s → 30 s) y jitter.
- Un *health check* cada 10 s mientras la app está en primer plano; si falla 3 veces, se pasa a modo «PC apagado».
- Al volver del segundo plano se fuerza reconexión.

## Control de reproducción

Los comandos viajan por WebSocket y el servidor los retransmite al cliente. Catálogo completo en [api.md](api.md).

| Acción | Comando |
|---|---|
| Reproducir | `play` con `mediaId` |
| Pausa / reanudar | `pause`, `resume`, `toggle` |
| Avanzar / retroceder | `seek` con `positionMs` o `deltaMs` |
| Volumen | `volume.set`, `volume.delta`, `mute` |
| Pistas | `audio.track`, `subtitle.track`, `subtitle.toggle` |
| Parar | `stop` |
| Navegar | `nav.up`, `nav.down`, `nav.left`, `nav.right`, `nav.select`, `nav.back`, `nav.home` |

El estado que difunde el cliente incluye `status`, `mediaId`, `positionMs`, `durationMs`, `volume`, `muted`, `audioTrack` y `subtitleTrack`, de modo que la barra de progreso del móvil se actualiza en vivo.

## Wake-on-LAN

Se envía el magic packet con `react-native-udp`:

```ts
import dgram from 'react-native-udp'

export function wake(mac: string, broadcast: string, port = 9) {
  const macBytes = Buffer.from(mac.replace(/[:-]/g, ''), 'hex')
  const packet = Buffer.alloc(102, 0xff)
  for (let i = 0; i < 16; i++) macBytes.copy(packet, 6 + i * 6)

  const socket = dgram.createSocket({ type: 'udp4' })
  socket.bind(0, () => {
    socket.setBroadcast(true)
    for (let i = 0; i < 3; i++) {
      socket.send(packet, 0, packet.length, port, '255.255.255.255')
      socket.send(packet, 0, packet.length, port, broadcast)
    }
    socket.close()
  })
}
```

Detalles que importan:

- Añadir el polyfill de `buffer` (`import { Buffer } from 'buffer'`); React Native no expone `Buffer` de forma global.
- Enviar a **ambas** direcciones: `255.255.255.255` y el broadcast de subred (por ejemplo `192.168.1.255`).
- Repetir 3–5 veces.
- El paquete viaja por UDP; no hay confirmación. Tras enviarlo, la app sondea `GET /health` durante 60 s.
- Requiere `INTERNET` y, según la versión de Android, `ACCESS_NETWORK_STATE`. No requiere root.

## Modo «PC apagado»

Si el servidor no responde:

- La biblioteca muestra el último catálogo cacheado (si existe) en modo solo lectura.
- El botón de encendido queda en primer plano.
- Al detectar el servidor, se reconecta solo y refresca el catálogo.

## Permisos

```xml
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.CAMERA" />
<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />
```

## Distribución

- `expo prebuild` + build de desarrollo (no vale Expo Go: `react-native-udp` es nativo).
- APK firmado en local o con EAS Build.
- Instalación directa en el móvil; actualizaciones manuales o con Obtainium.
- Sin dependencia de Google Play.

## Consideraciones Android

- Algunos fabricantes limitan el broadcast UDP en redes con «aislamiento de clientes»; debe desactivarse en el router.
- El ahorro de energía de la Wi-Fi puede retrasar paquetes; el envío repetido lo mitiga.
- La app no necesita servicio en segundo plano: todo es petición y respuesta.
