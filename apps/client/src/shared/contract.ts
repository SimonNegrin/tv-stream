import type { components, NavigationAction } from '@tvstream/shared'

// Tipos del contrato REST. Se reutilizan los esquemas generados desde OpenAPI
// y se completan los que el servidor devuelve con campos embebidos que huma no
// refleja en el esquema (mediaDetail y seriesDetail).
export type MediaSummary = components['schemas']['MediaSummary']
export type MediaDetail = components['schemas']['MediaDetail'] & components['schemas']['MediaSummary']
export type MediaList = components['schemas']['MediaListBody']
export type SeriesSummary = components['schemas']['SeriesSummary']
export type SeriesDetail = components['schemas']['SeriesDetail'] & components['schemas']['SeriesSummary']
export type SeriesList = components['schemas']['SeriesListBody']
export type ContinueItem = components['schemas']['ContinueItem']
export type ContinueList = components['schemas']['ContinueBody']
export type ProgressView = components['schemas']['ProgressView']
export type AudioTrack = components['schemas']['AudioTrack']
export type SubtitleView = components['schemas']['SubtitleView']
export type SystemInfo = components['schemas']['SystemInfoBody']
export type PairingCode = components['schemas']['PairingCodeBody']
export type PutProgressInput = components['schemas']['PutProgressInputBody']
export type ReviewItem = components['schemas']['ReviewItemView']
export type ReviewList = components['schemas']['ReviewBody']
export type PatchMediaInput = components['schemas']['PatchMediaInputBody']
export type PatchSeriesInput = components['schemas']['PatchSeriesInputBody']

export interface LibraryQuery {
  q?: string
  limit?: number
  offset?: number
}

export interface HealthBody {
  status: string
}

export type ClientErrorCode = 'network' | 'http' | 'not_found' | 'mpv' | 'config' | 'unknown'

export interface ClientError {
  code: ClientErrorCode
  message: string
  status?: number
}

export type Result<T> = { ok: true; data: T } | { ok: false; error: ClientError }

export type PlaybackMode = 'embedded' | 'windowed'

export type PlaybackStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'ended' | 'error'

export interface PlaybackState {
  status: PlaybackStatus
  mode: PlaybackMode | null
  mediaId?: string
  title?: string
  positionMs: number
  durationMs: number
  volume: number
  muted: boolean
  audioTrack?: number
  subtitleTrack?: number
  error?: string
}

export interface PlayMediaInput {
  mediaId: string
  /** Si es false, empieza desde el principio aunque haya progreso. */
  resume?: boolean
  audioIndex?: number
  subtitleIndex?: number
}

export interface PlaybackSeekInput {
  positionMs?: number
  deltaMs?: number
}

export interface MpvDiagnostics {
  available: boolean
  binary: string
  version?: string
  mode: PlaybackMode
  platform: string
  embeddedSupported: boolean
  display?: string
  wayland: boolean
  note?: string
  error?: string
}

export interface ClientConfig {
  serverUrl: string
  clientId: string
  version: string
  platform: string
  tokenConfigured: boolean
}

export interface ConnectionCheck {
  healthy: boolean
  serverUrl: string
  info?: SystemInfo
  error?: ClientError
}

export interface TvStreamBridge {
  config: {
    get(): Promise<Result<ClientConfig>>
    setServerUrl(serverUrl: string): Promise<Result<ClientConfig>>
    regenerateToken(): Promise<Result<ClientConfig>>
  }
  api: {
    checkConnection(): Promise<Result<ConnectionCheck>>
    listMovies(query?: LibraryQuery): Promise<Result<MediaList>>
    listSeries(query?: LibraryQuery): Promise<Result<SeriesList>>
    getSeries(id: string): Promise<Result<SeriesDetail>>
    recent(limit?: number): Promise<Result<MediaList>>
    continueWatching(limit?: number): Promise<Result<ContinueList>>
    getMedia(id: string): Promise<Result<MediaDetail>>
    reviewMetadata(): Promise<Result<ReviewList>>
    patchMedia(id: string, input: PatchMediaInput): Promise<Result<MediaDetail>>
    patchSeries(id: string, input: PatchSeriesInput): Promise<Result<SeriesDetail>>
    systemInfo(): Promise<Result<SystemInfo>>
    createPairingCode(): Promise<Result<PairingCode>>
  }
  playback: {
    play(input: PlayMediaInput): Promise<Result<PlaybackState>>
    pause(): Promise<Result<PlaybackState>>
    resume(): Promise<Result<PlaybackState>>
    toggle(): Promise<Result<PlaybackState>>
    seek(input: PlaybackSeekInput): Promise<Result<PlaybackState>>
    stop(): Promise<Result<PlaybackState>>
    setVolume(value: number): Promise<Result<PlaybackState>>
    setMuted(muted: boolean): Promise<Result<PlaybackState>>
    setAudioTrack(index: number): Promise<Result<PlaybackState>>
    setSubtitleTrack(index: number): Promise<Result<PlaybackState>>
    getState(): Promise<Result<PlaybackState>>
    onState(listener: (state: PlaybackState) => void): () => void
  }
  control: {
    onNav(listener: (action: NavigationAction) => void): () => void
  }
  mpv: {
    diagnose(): Promise<Result<MpvDiagnostics>>
  }
}
