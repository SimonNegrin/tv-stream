// Protocolo de control compartido entre el cliente TV, el servidor y el mando.
// Estas interfaces describen los mensajes del WebSocket de la Fase 4; el
// servidor todavía no expone el hub, pero el cliente ya usa los mismos tipos
// en su módulo `control`.

export type PlaybackStatus =
  | 'idle'
  | 'browsing'
  | 'playing'
  | 'paused'
  | 'buffering'
  | 'error'

export interface StatePayload {
  status: PlaybackStatus
  mediaId?: string
  title?: string
  positionMs: number
  durationMs: number
  volume: number
  muted: boolean
  audioTrack?: number
  subtitleTrack?: number
}

export type NavigationAction = 'up' | 'down' | 'left' | 'right' | 'select' | 'back' | 'home'

export type CommandName =
  | 'play'
  | 'pause'
  | 'resume'
  | 'toggle'
  | 'stop'
  | 'seek'
  | 'volume.set'
  | 'volume.delta'
  | 'mute'
  | 'audio.track'
  | 'subtitle.track'
  | 'subtitle.toggle'
  | 'nav.up'
  | 'nav.down'
  | 'nav.left'
  | 'nav.right'
  | 'nav.select'
  | 'nav.back'
  | 'nav.home'
  | 'system.shutdown'
  | 'system.reboot'

export type CommandPayload =
  | { mediaId: string }
  | { positionMs: number }
  | { deltaMs: number }
  | { value: number }
  | { delta: number }
  | { muted: boolean }
  | { index: number }
  | Record<string, never>
  | undefined

export interface Command {
  v: 1
  id?: string
  type: 'command'
  name: CommandName
  payload?: CommandPayload
}

export interface StateMessage {
  v: 1
  id?: string
  type: 'state'
  payload: StatePayload
}

export interface AckMessage {
  v: 1
  id?: string
  type: 'ack'
  payload: { ok: boolean; detail?: string }
}

export interface ErrorMessage {
  v: 1
  id?: string
  type: 'error'
  payload: { code: string; detail: string }
}

export interface HelloMessage {
  v: 1
  id?: string
  type: 'hello' | 'hello.ok'
  payload: { role: 'client' | 'remote'; protocol: number }
}

export type Envelope = Command | StateMessage | AckMessage | ErrorMessage | HelloMessage
