import { join } from 'node:path'
import { hostname } from 'node:os'
import {
  app,
  BrowserWindow,
  ipcMain,
  powerSaveBlocker,
  session,
  type IpcMainInvokeEvent
} from 'electron'
import type { NavigationAction } from '@tvstream/shared'
import { IPC } from '../shared/ipc'
import type { ClientError, ConnectionCheck, Result } from '../shared/contract'
import { ServerApi, normalizeServerUrl, toClientError } from './api'
import { SettingsStore } from './settings'
import { PlaybackService, playbackError } from './playback'
import { ControlHub } from './control'
import { diagnoseMpv, nativeWindowHandle } from './mpv'

app.setName('TV-Stream')

// `--wid` solo existe en X11. En Wayland se ejecuta Electron sobre XWayland
// para que el handle nativo siga siendo un XID incrustable.
if (process.platform === 'linux' && process.env.WAYLAND_DISPLAY && process.env.DISPLAY) {
  app.commandLine.appendSwitch('ozone-platform', 'x11')
}

if (process.env.TVSTREAM_CLIENT_DEBUG_PORT) {
  app.commandLine.appendSwitch('remote-debugging-port', process.env.TVSTREAM_CLIENT_DEBUG_PORT)
}

const gotSingleInstance = app.requestSingleInstanceLock()
if (!gotSingleInstance) {
  app.quit()
}

let mainWindow: BrowserWindow | null = null
let settings: SettingsStore
let api: ServerApi
let playback: PlaybackService
let control: ControlHub
let powerBlockerId: number | null = null
let quitting = false

function log(message: string): void {
  console.log(`[tvstream] ${message}`)
}

function result<T>(data: T): Result<T> {
  return { ok: true, data }
}

function failure(error: unknown, code: ClientError['code'] = 'unknown'): Result<never> {
  if (code === 'config') {
    return {
      ok: false,
      error: {
        code,
        message: error instanceof Error ? error.message : 'Configuración no válida'
      }
    }
  }
  return { ok: false, error: toClientError(error) }
}

function handle<T>(
  channel: string,
  handler: (event: IpcMainInvokeEvent, ...args: never[]) => Promise<Result<T>>
): void {
  ipcMain.handle(channel, async (event, ...args) => handler(event, ...(args as never[])))
}

function createServices(): void {
  const userData = app.getPath('userData')
  settings = new SettingsStore(userData)

  api = new ServerApi({
    serverUrl: settings.serverUrl,
    token: settings.token,
    deviceName: hostname(),
    onToken: (token) => settings.setToken(token)
  })

  const socketDir = process.env.XDG_RUNTIME_DIR
    ? join(process.env.XDG_RUNTIME_DIR, 'tvstream')
    : join(userData, 'run')

  playback = new PlaybackService(api, socketDir, {
    onState: (state) => {
      mainWindow?.webContents.send(IPC.playbackStateEvent, state)
      control.publish(state)
    },
    setWindowVisible: (visible) => {
      if (!mainWindow) return
      if (visible) {
        if (!mainWindow.isVisible()) mainWindow.show()
        mainWindow.focus()
      } else {
        mainWindow.hide()
      }
    },
    getWindowHandle: () => (mainWindow ? nativeWindowHandle(mainWindow) : undefined),
    log
  })

  control = new ControlHub({
    play: async (mediaId) => {
      await playback.play({ mediaId })
    },
    pause: async () => {
      await playback.pause()
    },
    resume: async () => {
      await playback.resume()
    },
    toggle: async () => {
      await playback.toggle()
    },
    stop: async () => {
      await playback.stop()
    },
    seek: async (input) => {
      await playback.seek(input)
    },
    setVolume: async (value) => {
      await playback.setVolume(value)
    },
    setMuted: async (muted) => {
      await playback.setMuted(muted)
    },
    setAudioTrack: async (index) => {
      await playback.setAudioTrack(index)
    },
    setSubtitleTrack: async (index) => {
      await playback.setSubtitleTrack(index)
    },
    navigate: (action: NavigationAction) => {
      mainWindow?.webContents.send(IPC.controlNavEvent, action)
    }
  })

  // Las carátulas y subtítulos también necesitan el token cuando auth está
  // activo. Solo se añade a peticiones dirigidas al servidor configurado.
  session.defaultSession.webRequest.onBeforeSendHeaders((details, callback) => {
    const token = api.getToken()
    if (token && (details.url === api.baseUrl || details.url.startsWith(`${api.baseUrl}/`))) {
      details.requestHeaders.Authorization = `Bearer ${token}`
    }
    callback({ requestHeaders: details.requestHeaders })
  })

  log(`servidor: ${api.baseUrl}`)
  log(`cliente: ${settings.clientId}`)
}

function registerIpc(): void {
  handle(IPC.configGet, async () => result(settings.view(app.getVersion(), process.platform)))

  handle(IPC.configSetServerUrl, async (_event, raw: string) => {
    try {
      normalizeServerUrl(raw)
    } catch (error) {
      return failure(error, 'config')
    }
    if (playback.state.status !== 'idle') {
      await playback.stop()
    }
    settings.setServerUrl(raw)
    api.configure(settings.serverUrl, settings.token)
    await api.ensureToken()
    return result(settings.view(app.getVersion(), process.platform))
  })

  handle(IPC.configRegenerateToken, async () => {
    settings.setToken(undefined)
    api.setToken(undefined)
    await api.bootstrap()
    return result(settings.view(app.getVersion(), process.platform))
  })

  handle(IPC.apiCheckConnection, async (): Promise<Result<ConnectionCheck>> => {
    try {
      await api.health()
    } catch (error) {
      return result({
        healthy: false,
        serverUrl: api.baseUrl,
        error: toClientError(error)
      })
    }
    await api.ensureToken()
    let info: Awaited<ReturnType<ServerApi['systemInfo']>> | undefined
    try {
      info = await api.systemInfo()
    } catch (error) {
      log(`no se pudo leer /system/info: ${toClientError(error).message}`)
    }
    return result({ healthy: true, serverUrl: api.baseUrl, info })
  })

  handle(IPC.apiListMovies, async (_event, query) => {
    try {
      return result(await api.listMovies(query ?? {}))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiListSeries, async (_event, query) => {
    try {
      return result(await api.listSeries(query ?? {}))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiGetSeries, async (_event, id: string) => {
    try {
      return result(await api.getSeries(id))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiRecent, async (_event, limit?: number) => {
    try {
      return result(await api.recent(limit))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiContinue, async (_event, limit?: number) => {
    try {
      return result(await api.continueWatching(limit))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiGetMedia, async (_event, id: string) => {
    try {
      return result(await api.getMedia(id))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiReviewMetadata, async () => {
    try {
      return result(await api.reviewMetadata())
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiPatchMedia, async (_event, id: string, input) => {
    try {
      return result(await api.patchMedia(id, input))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiPatchSeries, async (_event, id: string, input) => {
    try {
      return result(await api.patchSeries(id, input))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiSystemInfo, async () => {
    try {
      return result(await api.systemInfo())
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.apiCreatePairingCode, async () => {
    try {
      await api.ensureToken()
      return result(await api.createPairingCode(settings.clientId))
    } catch (error) {
      return failure(error)
    }
  })

  handle(IPC.playbackPlay, async (_event, input) => {
    try {
      return result(await playback.play(input))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackPause, async () => {
    try {
      return result(await playback.pause())
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackResume, async () => {
    try {
      return result(await playback.resume())
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackToggle, async () => {
    try {
      return result(await playback.toggle())
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackSeek, async (_event, input) => {
    try {
      return result(await playback.seek(input))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackStop, async () => {
    try {
      return result(await playback.stop())
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackSetVolume, async (_event, value: number) => {
    try {
      return result(await playback.setVolume(value))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackSetMuted, async (_event, muted: boolean) => {
    try {
      return result(await playback.setMuted(muted))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackSetAudioTrack, async (_event, index: number) => {
    try {
      return result(await playback.setAudioTrack(index))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackSetSubtitleTrack, async (_event, index: number) => {
    try {
      return result(await playback.setSubtitleTrack(index))
    } catch (error) {
      return { ok: false, error: playbackError(error) }
    }
  })

  handle(IPC.playbackGetState, async () => result(playback.state))

  handle(IPC.mpvDiagnose, async () => {
    try {
      return result(await diagnoseMpv())
    } catch (error) {
      return failure(error, 'mpv' as ClientError['code'])
    }
  })
}

function handlePlaybackKeys(window: BrowserWindow): void {
  window.webContents.on('before-input-event', (event, input) => {
    if (playback.state.status === 'idle' || input.type !== 'keyDown') return
    const key = input.key
    if (key === ' ' || key.toLowerCase() === 'k') {
      event.preventDefault()
      void playback.toggle()
      return
    }
    if (key === 'ArrowLeft') {
      event.preventDefault()
      void playback.seek({ deltaMs: -10000 })
      return
    }
    if (key === 'ArrowRight') {
      event.preventDefault()
      void playback.seek({ deltaMs: 10000 })
      return
    }
    if (key === 'Escape' || key.toLowerCase() === 'q') {
      event.preventDefault()
      void playback.stop()
    }
  })
}

function createWindow(): void {
  const kiosk = process.env.TVSTREAM_CLIENT_WINDOWED !== '1'
  mainWindow = new BrowserWindow({
    width: 1280,
    height: 800,
    show: false,
    fullscreen: kiosk,
    kiosk,
    frame: false,
    autoHideMenuBar: true,
    backgroundColor: '#05070b',
    title: 'TV-Stream',
    webPreferences: {
      preload: join(__dirname, '../preload/index.js'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
      spellcheck: false,
      webSecurity: true
    }
  })

  mainWindow.once('ready-to-show', () => {
    mainWindow?.show()
    if (process.env.TVSTREAM_CLIENT_DEVTOOLS === '1') {
      mainWindow?.webContents.openDevTools({ mode: 'detach' })
    }
  })

  mainWindow.webContents.setWindowOpenHandler(() => ({ action: 'deny' }))
  mainWindow.webContents.on('will-navigate', (event) => {
    event.preventDefault()
  })
  mainWindow.on('closed', () => {
    mainWindow = null
  })

  handlePlaybackKeys(mainWindow)

  const devUrl = process.env.ELECTRON_RENDERER_URL
  if (devUrl) {
    void mainWindow.loadURL(devUrl)
  } else {
    void mainWindow.loadFile(join(__dirname, '../renderer/index.html'))
  }
}

app.on('second-instance', () => {
  if (!mainWindow) return
  if (mainWindow.isMinimized()) mainWindow.restore()
  mainWindow.show()
  mainWindow.focus()
})

app.whenReady().then(async () => {
  createServices()
  registerIpc()
  createWindow()
  void api.ensureToken()
  powerBlockerId = powerSaveBlocker.start('prevent-display-sleep')

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) createWindow()
  })
})

app.on('window-all-closed', () => {
  app.quit()
})

app.on('before-quit', (event) => {
  if (quitting) return
  quitting = true
  event.preventDefault()
  if (powerBlockerId !== null) {
    powerSaveBlocker.stop(powerBlockerId)
    powerBlockerId = null
  }
  void (async () => {
    await playback?.shutdown().catch(() => undefined)
    await control?.detach().catch(() => undefined)
    app.quit()
  })()
})
