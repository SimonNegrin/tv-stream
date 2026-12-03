import type {
  ClientError,
  MediaDetail,
  PlayMediaInput,
  PlaybackMode,
  PlaybackSeekInput,
  PlaybackState
} from '../shared/contract'
import { ApiError, ServerApi, toClientError } from './api'
import {
  MpvSession,
  detectPlaybackMode,
  nativeWindowHandle,
  type MpvStartOptions
} from './mpv'

interface PlaybackCallbacks {
  onState: (state: PlaybackState) => void
  setWindowVisible: (visible: boolean) => void
  getWindowHandle?: () => string | undefined
  log?: (message: string) => void
}

interface ActivePlayback {
  session: MpvSession
  media: MediaDetail
  mode: PlaybackMode
  startedAt: number
}

const PROGRESS_INTERVAL_MS = 5000
const MIN_RESUME_MS = 5000
const END_GUARD_MS = 10000

export class PlaybackService {
  private readonly api: ServerApi
  private readonly callbacks: PlaybackCallbacks
  private readonly socketDir: string
  private active: ActivePlayback | null = null
  private progressTimer: NodeJS.Timeout | null = null
  private reporting = false
  private stateValue: PlaybackState

  constructor(api: ServerApi, socketDir: string, callbacks: PlaybackCallbacks) {
    this.api = api
    this.callbacks = callbacks
    this.socketDir = socketDir
    this.stateValue = this.idleState()
  }

  get state(): PlaybackState {
    return { ...this.stateValue }
  }

  async play(input: PlayMediaInput): Promise<PlaybackState> {
    if (this.active) {
      await this.stop()
    }

    let media: MediaDetail
    try {
      media = await this.api.getMedia(input.mediaId)
    } catch (error) {
      const clientError = toClientError(error)
      this.setError(clientError.message)
      throw error
    }

    if (media.matchStatus === 'missing') {
      const message = 'El archivo de este título ya no está disponible'
      this.setError(message)
      throw new Error(message)
    }

    await this.probeStream(media)

    const resume = input.resume !== false
    const progress = media.progress
    let startPositionMs = 0
    if (resume && progress && !progress.watched && progress.positionMs >= MIN_RESUME_MS) {
      const maxStart = Math.max(0, (progress.durationMs || media.durationMs || 0) - END_GUARD_MS)
      startPositionMs = maxStart > 0 ? Math.min(progress.positionMs, maxStart) : progress.positionMs
    }

    const subtitleUrls = (media.subtitles || [])
      .filter((subtitle) => subtitle.source === 'external' && subtitle.url)
      .map((subtitle) => this.api.resolveUrl(subtitle.url as string))

    const initialMode = detectPlaybackMode()
    let mode = initialMode
    let windowHandle: string | undefined
    if (mode === 'embedded') {
      windowHandle = this.callbacks.getWindowHandle?.()
      if (!windowHandle) mode = 'windowed'
    }

    try {
      await this.startSession(media, mode, windowHandle, startPositionMs, subtitleUrls, input)
      return this.state
    } catch (error) {
      if (mode === 'embedded') {
        this.callbacks.log?.('Falló mpv embebido; se reintenta en ventana propia')
        this.callbacks.setWindowVisible(true)
        try {
          await this.startSession(media, 'windowed', undefined, startPositionMs, subtitleUrls, input)
          return this.state
        } catch (fallbackError) {
          const message = fallbackError instanceof Error ? fallbackError.message : 'mpv no pudo reproducir el título'
          this.setError(message)
          throw fallbackError
        }
      }
      const message = error instanceof Error ? error.message : 'mpv no pudo reproducir el título'
      this.setError(message)
      throw error
    }
  }

  private async startSession(
    media: MediaDetail,
    mode: PlaybackMode,
    windowHandle: string | undefined,
    startPositionMs: number,
    subtitleUrls: string[],
    input: PlayMediaInput
  ): Promise<void> {
    const options: MpvStartOptions = {
      mediaId: media.id,
      title: displayTitle(media),
      streamUrl: this.api.resolveUrl(media.streamUrl),
      startPositionMs,
      subtitleUrls,
      authToken: this.api.getToken(),
      mode,
      windowHandle,
      socketDir: this.socketDir
    }
    const session = new MpvSession(options)
    this.active = { session, media, mode, startedAt: Date.now() }
    this.stateValue = {
      status: 'loading',
      mode,
      mediaId: media.id,
      title: displayTitle(media),
      positionMs: startPositionMs,
      durationMs: media.durationMs || media.progress?.durationMs || 0,
      volume: 100,
      muted: false
    }
    this.callbacks.onState(this.state)

    session.on('state', (state: PlaybackState) => {
      if (this.active?.session !== session) return
      this.stateValue = state
      this.callbacks.onState(this.state)
    })

    session.on('loaded', () => {
      if (this.active?.session !== session) return
      this.callbacks.log?.(`mpv cargado (${mode})`)
      if (mode === 'windowed') {
        this.callbacks.setWindowVisible(false)
      }
      this.startProgressTimer()
      if (input.audioIndex !== undefined) {
        void session.setAudioTrack(input.audioIndex).catch(() => undefined)
      }
      if (input.subtitleIndex !== undefined) {
        void session.setSubtitleTrack(input.subtitleIndex).catch(() => undefined)
      }
    })

    session.on('pause', (paused: boolean) => {
      if (this.active?.session !== session) return
      if (paused) {
        void this.reportProgress(false)
      }
    })

    session.on('end-file', () => {
      if (this.active?.session !== session) return
      void this.reportProgress(true)
    })

    session.on('failed', (message: string) => {
      if (this.active?.session !== session) return
      this.callbacks.setWindowVisible(true)
      this.stopProgressTimer()
      this.stateValue = {
        ...this.stateValue,
        status: 'error',
        error: message
      }
      this.callbacks.onState(this.state)
      void this.reportProgress(false)
    })

    session.on('exited', () => {
      if (this.active?.session !== session) return
      this.callbacks.setWindowVisible(true)
      this.stopProgressTimer()
      void this.reportProgress(false)
      this.active = null
    })

    try {
      await session.start()
    } catch (error) {
      this.active = null
      this.callbacks.setWindowVisible(true)
      this.stopProgressTimer()
      await session.stop().catch(() => undefined)
      throw error
    }
  }

  private async probeStream(media: MediaDetail): Promise<void> {
    const url = this.api.resolveUrl(media.streamUrl)
    const headers: Record<string, string> = {}
    const token = this.api.getToken()
    if (token) headers.Authorization = `Bearer ${token}`
    try {
      const response = await fetch(url, {
        method: 'HEAD',
        headers,
        signal: AbortSignal.timeout(6000)
      })
      if (response.status === 410) {
        throw new Error('El archivo de este título ya no está disponible')
      }
      if (response.status === 404) {
        throw new Error('El archivo de este título no se encuentra en el servidor')
      }
      if (response.status === 401 || response.status === 403) {
        throw new Error('El servidor rechazó el acceso al vídeo')
      }
    } catch (error) {
      if (error instanceof Error && /disponible|encuentra|rechazó/.test(error.message)) {
        throw error
      }
      // Si el HEAD falla por red, se deja que mpv intente reproducir y falle.
    }
  }

  async stop(): Promise<PlaybackState> {
    const active = this.active
    if (!active) {
      this.stateValue = this.idleState()
      this.callbacks.onState(this.state)
      return this.state
    }

    this.stopProgressTimer()
    await this.reportProgress(false)
    this.stateValue = {
      ...this.stateValue,
      status: 'idle',
      positionMs: this.stateValue.positionMs
    }
    this.callbacks.onState(this.state)
    await active.session.stop().catch(() => undefined)
    this.active = null
    this.callbacks.setWindowVisible(true)
    return this.state
  }

  async pause(): Promise<PlaybackState> {
    await this.active?.session.pause()
    return this.state
  }

  async resume(): Promise<PlaybackState> {
    await this.active?.session.resume()
    return this.state
  }

  async toggle(): Promise<PlaybackState> {
    await this.active?.session.togglePause()
    return this.state
  }

  async seek(input: PlaybackSeekInput): Promise<PlaybackState> {
    if (!this.active) return this.state
    const current = this.stateValue.positionMs
    const target =
      input.positionMs !== undefined
        ? Math.max(0, input.positionMs)
        : Math.max(0, current + (input.deltaMs || 0))
    await this.active.session.seek(target)
    return this.state
  }

  async setVolume(value: number): Promise<PlaybackState> {
    await this.active?.session.setVolume(value)
    return this.state
  }

  async setMuted(muted: boolean): Promise<PlaybackState> {
    await this.active?.session.setMuted(muted)
    return this.state
  }

  async setAudioTrack(index: number): Promise<PlaybackState> {
    await this.active?.session.setAudioTrack(index)
    return this.state
  }

  async setSubtitleTrack(index: number): Promise<PlaybackState> {
    await this.active?.session.setSubtitleTrack(index)
    return this.state
  }

  async shutdown(): Promise<void> {
    this.stopProgressTimer()
    await this.reportProgress(false)
    await this.active?.session.stop().catch(() => undefined)
    this.active = null
  }

  private startProgressTimer(): void {
    this.stopProgressTimer()
    this.progressTimer = setInterval(() => {
      void this.reportProgress(false)
    }, PROGRESS_INTERVAL_MS)
  }

  private stopProgressTimer(): void {
    if (this.progressTimer) {
      clearInterval(this.progressTimer)
      this.progressTimer = null
    }
  }

  private async reportProgress(force: boolean): Promise<void> {
    const active = this.active
    if (!active || this.reporting) return
    const state = this.stateValue
    if (!state.mediaId) return
    let position = state.positionMs
    const duration = state.durationMs
    if (state.status === 'ended' || force) {
      position = duration > 0 ? duration : position
    }
    if (position <= 0 || duration <= 0) return
    this.reporting = true
    try {
      await this.api.putProgress(state.mediaId, {
        positionMs: Math.round(position),
        durationMs: Math.round(duration)
      })
    } catch (error) {
      this.callbacks.log?.(`No se pudo guardar el progreso: ${error instanceof Error ? error.message : String(error)}`)
    } finally {
      this.reporting = false
    }
  }

  private setError(message: string): void {
    this.stateValue = {
      ...this.stateValue,
      status: 'error',
      error: message
    }
    this.callbacks.onState(this.state)
  }

  private idleState(): PlaybackState {
    return {
      status: 'idle',
      mode: null,
      positionMs: 0,
      durationMs: 0,
      volume: 100,
      muted: false
    }
  }
}

export function displayTitle(media: MediaDetail): string {
  if (media.kind === 'episode') {
    const season = media.season ? `T${String(media.season).padStart(2, '0')}` : ''
    const episode = media.episode ? `E${String(media.episode).padStart(2, '0')}` : ''
    return [media.title, [season, episode].filter(Boolean).join('')].filter(Boolean).join(' · ')
  }
  return media.year ? `${media.title} (${media.year})` : media.title
}

export function playbackError(error: unknown): ClientError {
  if (error instanceof ApiError) return toClientError(error)
  if (error instanceof Error) return { code: 'mpv', message: error.message }
  return { code: 'unknown', message: 'No se pudo iniciar la reproducción' }
}
