import { contextBridge, ipcRenderer } from 'electron'
import type {
  ClientError,
  Result,
  TvStreamBridge
} from '../shared/contract'
import type { NavigationAction } from '@tvstream/shared'
import { IPC } from '../shared/ipc'

function preloadError(error: unknown): ClientError {
  return {
    code: 'unknown',
    message: error instanceof Error ? error.message : 'Error de comunicación con el proceso principal'
  }
}

async function invoke<T>(channel: string, ...args: unknown[]): Promise<Result<T>> {
  try {
    return (await ipcRenderer.invoke(channel, ...args)) as Result<T>
  } catch (error) {
    return { ok: false, error: preloadError(error) }
  }
}

const bridge: TvStreamBridge = {
  config: {
    get: () => invoke(IPC.configGet),
    setServerUrl: (serverUrl) => invoke(IPC.configSetServerUrl, serverUrl),
    regenerateToken: () => invoke(IPC.configRegenerateToken)
  },
  api: {
    checkConnection: () => invoke(IPC.apiCheckConnection),
    listMovies: (query) => invoke(IPC.apiListMovies, query),
    listSeries: (query) => invoke(IPC.apiListSeries, query),
    getSeries: (id) => invoke(IPC.apiGetSeries, id),
    recent: (limit) => invoke(IPC.apiRecent, limit),
    continueWatching: (limit) => invoke(IPC.apiContinue, limit),
    getMedia: (id) => invoke(IPC.apiGetMedia, id),
    reviewMetadata: () => invoke(IPC.apiReviewMetadata),
    patchMedia: (id, input) => invoke(IPC.apiPatchMedia, id, input),
    patchSeries: (id, input) => invoke(IPC.apiPatchSeries, id, input),
    systemInfo: () => invoke(IPC.apiSystemInfo),
    createPairingCode: () => invoke(IPC.apiCreatePairingCode)
  },
  playback: {
    play: (input) => invoke(IPC.playbackPlay, input),
    pause: () => invoke(IPC.playbackPause),
    resume: () => invoke(IPC.playbackResume),
    toggle: () => invoke(IPC.playbackToggle),
    seek: (input) => invoke(IPC.playbackSeek, input),
    stop: () => invoke(IPC.playbackStop),
    setVolume: (value) => invoke(IPC.playbackSetVolume, value),
    setMuted: (muted) => invoke(IPC.playbackSetMuted, muted),
    setAudioTrack: (index) => invoke(IPC.playbackSetAudioTrack, index),
    setSubtitleTrack: (index) => invoke(IPC.playbackSetSubtitleTrack, index),
    getState: () => invoke(IPC.playbackGetState),
    onState: (listener) => {
      const wrapped = (_event: Electron.IpcRendererEvent, state: Parameters<typeof listener>[0]): void => {
        listener(state)
      }
      ipcRenderer.on(IPC.playbackStateEvent, wrapped)
      return () => {
        ipcRenderer.removeListener(IPC.playbackStateEvent, wrapped)
      }
    }
  },
  control: {
    onNav: (listener) => {
      const wrapped = (_event: Electron.IpcRendererEvent, action: NavigationAction): void => {
        listener(action)
      }
      ipcRenderer.on(IPC.controlNavEvent, wrapped)
      return () => {
        ipcRenderer.removeListener(IPC.controlNavEvent, wrapped)
      }
    }
  },
  mpv: {
    diagnose: () => invoke(IPC.mpvDiagnose)
  }
}

contextBridge.exposeInMainWorld('tvstream', bridge)
