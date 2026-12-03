import type {
  Command,
  CommandName,
  NavigationAction,
  PlaybackStatus as ProtocolStatus,
  StatePayload
} from '@tvstream/shared'
import type { PlaybackState } from '../shared/contract'

export interface ControlHandlers {
  play(mediaId: string): Promise<void>
  pause(): Promise<void>
  resume(): Promise<void>
  toggle(): Promise<void>
  stop(): Promise<void>
  seek(input: { positionMs?: number; deltaMs?: number }): Promise<void>
  setVolume(value: number): Promise<void>
  setMuted(muted: boolean): Promise<void>
  setAudioTrack(index: number): Promise<void>
  setSubtitleTrack(index: number): Promise<void>
  navigate(action: NavigationAction): void
  systemShutdown?: () => Promise<void>
  systemReboot?: () => Promise<void>
}

/**
 * Transporte del canal de control. En la Fase 4 lo implementará el WebSocket
 * del servidor (`/api/v1/ws/client`). El hub no asume ningún transporte: si no
 * hay ninguno conectado, los comandos simplemente no llegan.
 */
export interface ControlTransport {
  start(dispatch: (command: Command) => void): Promise<void>
  sendState(state: StatePayload): void
  close(): Promise<void>
}

export interface ControlResult {
  ok: boolean
  detail?: string
}

const NAV_COMMANDS: Record<string, NavigationAction> = {
  'nav.up': 'up',
  'nav.down': 'down',
  'nav.left': 'left',
  'nav.right': 'right',
  'nav.select': 'select',
  'nav.back': 'back',
  'nav.home': 'home'
}

export class ControlHub {
  private readonly handlers: ControlHandlers
  private transport: ControlTransport | null = null
  private state: StatePayload = idleState()

  constructor(handlers: ControlHandlers) {
    this.handlers = handlers
  }

  async attach(transport: ControlTransport): Promise<void> {
    this.transport = transport
    await transport.start((command) => {
      void this.execute(command)
    })
    transport.sendState(this.state)
  }

  detach(): Promise<void> {
    const transport = this.transport
    this.transport = null
    return transport ? transport.close() : Promise.resolve()
  }

  publish(playback: PlaybackState): void {
    this.state = toProtocolState(playback)
    this.transport?.sendState(this.state)
  }

  getState(): StatePayload {
    return { ...this.state }
  }

  async execute(command: Command): Promise<ControlResult> {
    if (command.type !== 'command') {
      return { ok: false, detail: 'El mensaje no es un comando' }
    }
    try {
      await this.dispatch(command)
      return { ok: true }
    } catch (error) {
      return {
        ok: false,
        detail: error instanceof Error ? error.message : 'Error al ejecutar el comando'
      }
    }
  }

  private async dispatch(command: Command): Promise<void> {
    const payload = command.payload as Record<string, unknown> | undefined
    const name = command.name as CommandName

    const nav = NAV_COMMANDS[name]
    if (nav) {
      this.handlers.navigate(nav)
      return
    }

    switch (name) {
      case 'play': {
        const mediaId = payload?.mediaId
        if (typeof mediaId !== 'string' || !mediaId) {
          throw new Error('play requiere mediaId')
        }
        await this.handlers.play(mediaId)
        return
      }
      case 'pause':
        await this.handlers.pause()
        return
      case 'resume':
        await this.handlers.resume()
        return
      case 'toggle':
        await this.handlers.toggle()
        return
      case 'stop':
        await this.handlers.stop()
        return
      case 'seek': {
        const positionMs = payload?.positionMs
        const deltaMs = payload?.deltaMs
        if (typeof positionMs !== 'number' && typeof deltaMs !== 'number') {
          throw new Error('seek requiere positionMs o deltaMs')
        }
        await this.handlers.seek({
          positionMs: typeof positionMs === 'number' ? positionMs : undefined,
          deltaMs: typeof deltaMs === 'number' ? deltaMs : undefined
        })
        return
      }
      case 'volume.set': {
        const value = payload?.value
        if (typeof value !== 'number') throw new Error('volume.set requiere value')
        await this.handlers.setVolume(value)
        return
      }
      case 'volume.delta': {
        const delta = payload?.delta
        if (typeof delta !== 'number') throw new Error('volume.delta requiere delta')
        await this.handlers.setVolume(this.state.volume + delta)
        return
      }
      case 'mute': {
        const muted = payload?.muted
        if (typeof muted !== 'boolean') throw new Error('mute requiere muted')
        await this.handlers.setMuted(muted)
        return
      }
      case 'audio.track': {
        const index = payload?.index
        if (typeof index !== 'number') throw new Error('audio.track requiere index')
        await this.handlers.setAudioTrack(index)
        return
      }
      case 'subtitle.track': {
        const index = payload?.index
        if (typeof index !== 'number') throw new Error('subtitle.track requiere index')
        await this.handlers.setSubtitleTrack(index)
        return
      }
      case 'subtitle.toggle':
        await this.handlers.setSubtitleTrack(this.state.subtitleTrack === undefined ? 0 : -1)
        return
      case 'system.shutdown':
        if (!this.handlers.systemShutdown) throw new Error('Apagado no disponible')
        await this.handlers.systemShutdown()
        return
      case 'system.reboot':
        if (!this.handlers.systemReboot) throw new Error('Reinicio no disponible')
        await this.handlers.systemReboot()
        return
      default:
        throw new Error(`Comando no soportado: ${String(name)}`)
    }
  }
}

function toProtocolState(playback: PlaybackState): StatePayload {
  return {
    status: mapStatus(playback.status),
    mediaId: playback.mediaId,
    title: playback.title,
    positionMs: playback.positionMs,
    durationMs: playback.durationMs,
    volume: playback.volume,
    muted: playback.muted,
    audioTrack: playback.audioTrack,
    subtitleTrack: playback.subtitleTrack
  }
}

function mapStatus(status: PlaybackState['status']): ProtocolStatus {
  switch (status) {
    case 'loading':
      return 'buffering'
    case 'playing':
      return 'playing'
    case 'paused':
      return 'paused'
    case 'error':
      return 'error'
    case 'ended':
    case 'idle':
    default:
      return 'idle'
  }
}

function idleState(): StatePayload {
  return {
    status: 'idle',
    positionMs: 0,
    durationMs: 0,
    volume: 100,
    muted: false
  }
}
