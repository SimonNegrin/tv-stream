import { execFile, spawn, type ChildProcess } from 'node:child_process'
import { EventEmitter } from 'node:events'
import { existsSync, mkdirSync, rmSync } from 'node:fs'
import { createConnection, type Socket } from 'node:net'
import { join } from 'node:path'
import type { MpvDiagnostics, PlaybackMode, PlaybackState } from '../shared/contract'

export interface MpvStartOptions {
  mediaId: string
  title: string
  streamUrl: string
  startPositionMs: number
  subtitleUrls: string[]
  authToken?: string
  mode: PlaybackMode
  windowHandle?: string
  socketDir: string
  binary?: string
}

interface MpvResponse {
  event?: string
  name?: string
  data?: unknown
  reason?: string
  error?: string
  request_id?: number
  id?: number
  idle?: boolean
}

interface PendingRequest {
  resolve: (value: unknown) => void
  reject: (error: Error) => void
  timer: NodeJS.Timeout
}

const OBSERVED_PROPERTIES: Array<[number, string]> = [
  [1, 'time-pos'],
  [2, 'duration'],
  [3, 'pause'],
  [4, 'volume'],
  [5, 'mute'],
  [6, 'aid'],
  [7, 'sid'],
  [8, 'eof-reached'],
  [9, 'media-title']
]

export function resolveMpvBinary(): string {
  return process.env.TVSTREAM_MPV_BIN || 'mpv'
}

export function detectPlaybackMode(platform = process.platform): PlaybackMode {
  const override = process.env.TVSTREAM_MPV_MODE
  if (override === 'embedded' || override === 'windowed') return override
  const embeddedSupported = platform === 'linux' && Boolean(process.env.DISPLAY)
  return embeddedSupported ? 'embedded' : 'windowed'
}

export function nativeWindowHandle(window: { getNativeWindowHandle(): Buffer }): string | undefined {
  try {
    const buffer = window.getNativeWindowHandle()
    if (buffer.length >= 8) {
      return buffer.readBigUInt64LE(0).toString()
    }
    if (buffer.length >= 4) {
      return buffer.readUInt32LE(0).toString()
    }
    return undefined
  } catch {
    return undefined
  }
}

export async function diagnoseMpv(): Promise<MpvDiagnostics> {
  const binary = resolveMpvBinary()
  const platform = process.platform
  const display = process.env.DISPLAY
  const mode = detectPlaybackMode()
  const embeddedSupported = platform === 'linux' && Boolean(display)
  const base: MpvDiagnostics = {
    available: false,
    binary,
    mode,
    platform,
    embeddedSupported,
    display,
    wayland: Boolean(process.env.WAYLAND_DISPLAY)
  }

  return new Promise((resolve) => {
    execFile(binary, ['--version'], { timeout: 5000 }, (error, stdout, stderr) => {
      if (error) {
        resolve({
          ...base,
          error: stderr?.trim() || error.message || 'No se pudo ejecutar mpv'
        })
        return
      }
      const firstLine = stdout.split('\n')[0]?.trim() || ''
      const tokens = firstLine.split(/\s+/)
      const version =
        tokens[0]?.toLowerCase() === 'mpv' && tokens[1] ? tokens[1] : firstLine.split('Copyright')[0]?.trim() || firstLine
      resolve({
        ...base,
        available: true,
        version,
        note:
          mode === 'embedded'
            ? 'mpv se incrustará con --wid en la ventana de Electron (X11).'
            : platform === 'linux'
              ? 'Sin DISPLAY: mpv se abrirá en su propia ventana.'
              : 'En esta plataforma mpv se abre en su propia ventana a pantalla completa.'
      })
    })
  })
}

/** Una sesión mpv = un proceso. Control por JSON IPC sobre socket Unix. */
export class MpvSession extends EventEmitter {
  private readonly options: MpvStartOptions
  private process: ChildProcess | null = null
  private socket: Socket | null = null
  private socketPath = ''
  private buffer = ''
  private pending = new Map<number, PendingRequest>()
  private nextRequestId = 1
  private loaded = false
  private closed = false
  private stopping = false
  private ended = false
  private startPositionMs: number
  private stateValue: PlaybackState
  private readonly binary: string

  constructor(options: MpvStartOptions) {
    super()
    this.options = options
    this.binary = options.binary || resolveMpvBinary()
    this.startPositionMs = Math.max(0, options.startPositionMs)
    this.stateValue = {
      status: 'loading',
      mode: options.mode,
      mediaId: options.mediaId,
      title: options.title,
      positionMs: this.startPositionMs,
      durationMs: 0,
      volume: 100,
      muted: false
    }
  }

  get state(): PlaybackState {
    return { ...this.stateValue }
  }

  get isLoaded(): boolean {
    return this.loaded
  }

  get isAlive(): boolean {
    return Boolean(this.process && !this.closed)
  }

  async start(): Promise<void> {
    const dir = this.options.socketDir
    mkdirSync(dir, { recursive: true })
    this.socketPath = join(dir, `mpv-${process.pid}-${Date.now()}.sock`)
    rmSync(this.socketPath, { force: true })

    const args = this.buildArguments()
    const env = { ...process.env }
    // En modo incrustado se usa X11/XWayland; mpv no debe intentar Wayland.
    // En ventana propia se conserva Wayland para que el fallback funcione.
    if (this.options.mode === 'embedded') {
      delete env.WAYLAND_DISPLAY
    }

    const child = spawn(this.binary, args, {
      stdio: ['ignore', 'ignore', 'pipe'],
      env
    })
    this.process = child

    child.stderr?.setEncoding('utf8')
    child.stderr?.on('data', (chunk: string) => {
      const text = chunk.trim()
      if (text) this.emit('log', text)
    })

    const spawnFailure = new Promise<never>((_, reject) => {
      child.once('error', (error) => {
        const message =
          (error as NodeJS.ErrnoException).code === 'ENOENT'
            ? `No se encontró mpv (${this.binary}). Instálalo o ajusta TVSTREAM_MPV_BIN.`
            : `No se pudo iniciar mpv: ${error.message}`
        this.fail(message)
        reject(new Error(message))
      })
    })

    child.on('exit', (code, signal) => {
      this.handleExit(code, signal)
    })

    await Promise.race([this.connectWithRetry(), spawnFailure])
    await this.observeProperties()
  }

  private buildArguments(): string[] {
    const args = [
      '--no-config',
      `--input-ipc-server=${this.socketPath}`,
      '--no-terminal',
      '--really-quiet',
      '--hwdec=auto',
      '--osc=yes',
      '--sub-auto=no',
      '--cache=yes',
      '--cache-secs=30',
      '--alang=spa,es,eng',
      '--slang=spa,es,eng',
      '--keep-open=no',
      '--idle=no',
      '--force-window=yes',
      `--title=${this.options.title}`
    ]

    if (this.options.mode === 'embedded' && this.options.windowHandle) {
      args.push(`--wid=${this.options.windowHandle}`, '--vo=gpu', '--gpu-context=x11egl')
    } else {
      args.push('--fullscreen', '--no-border')
    }

    if (this.startPositionMs > 0) {
      args.push(`--start=${(this.startPositionMs / 1000).toFixed(3)}`)
    }

    for (const url of this.options.subtitleUrls) {
      args.push(`--sub-file=${url}`)
    }

    if (this.options.authToken) {
      args.push(`--http-header-fields=Authorization: Bearer ${this.options.authToken}`)
    }

    args.push(this.options.streamUrl)
    return args
  }

  private async connectWithRetry(): Promise<void> {
    const deadline = Date.now() + 10000
    let lastError: Error | undefined

    while (Date.now() < deadline) {
      if (this.closed) throw new Error('mpv se cerró antes de conectar el IPC')
      if (existsSync(this.socketPath)) {
        try {
          await this.connect()
          return
        } catch (error) {
          lastError = error instanceof Error ? error : new Error(String(error))
        }
      }
      await new Promise((resolve) => setTimeout(resolve, 120))
    }

    throw lastError || new Error('No se pudo conectar con el IPC de mpv')
  }

  private connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      const socket = createConnection(this.socketPath)
      const onError = (error: Error): void => {
        socket.destroy()
        reject(error)
      }
      socket.once('error', onError)
      socket.once('connect', () => {
        socket.off('error', onError)
        this.socket = socket
        socket.setEncoding('utf8')
        socket.on('data', (chunk: string) => this.handleData(chunk))
        socket.on('error', (error) => this.emit('log', `IPC: ${error.message}`))
        socket.on('close', () => {
          this.socket = null
        })
        resolve()
      })
    })
  }

  private handleData(chunk: string): void {
    this.buffer += chunk
    let index = this.buffer.indexOf('\n')
    while (index !== -1) {
      const line = this.buffer.slice(0, index).trim()
      this.buffer = this.buffer.slice(index + 1)
      if (line) this.handleMessage(line)
      index = this.buffer.indexOf('\n')
    }
  }

  private handleMessage(line: string): void {
    let message: MpvResponse
    try {
      message = JSON.parse(line) as MpvResponse
    } catch {
      return
    }

    if (message.request_id !== undefined) {
      const pending = this.pending.get(message.request_id)
      if (pending) {
        clearTimeout(pending.timer)
        this.pending.delete(message.request_id)
        if (message.error && message.error !== 'success') {
          pending.reject(new Error(`mpv: ${message.error}`))
        } else {
          pending.resolve(message.data)
        }
      }
      return
    }

    if (message.event === 'property-change' && message.name) {
      this.handleProperty(message.name, message.data)
      return
    }

    if (message.event === 'file-loaded') {
      this.loaded = true
      if (this.stateValue.status === 'loading') {
        this.updateState({ status: 'playing' })
      }
      this.emit('loaded')
      return
    }

    if (message.event === 'end-file') {
      const reason = message.reason || 'unknown'
      if (reason === 'eof') {
        this.ended = true
        const duration = this.stateValue.durationMs
        this.updateState({
          status: 'ended',
          positionMs: duration > 0 ? duration : this.stateValue.positionMs
        })
      }
      this.emit('end-file', reason)
      return
    }

    if (message.event === 'shutdown') {
      this.emit('shutdown')
    }
  }

  private handleProperty(name: string, data: unknown): void {
    switch (name) {
      case 'time-pos': {
        if (typeof data === 'number' && Number.isFinite(data)) {
          const positionMs = Math.max(0, Math.round(data * 1000))
          if (Math.abs(positionMs - this.stateValue.positionMs) >= 200) {
            this.updateState({ positionMs })
          }
        }
        break
      }
      case 'duration': {
        if (typeof data === 'number' && Number.isFinite(data)) {
          this.updateState({ durationMs: Math.max(0, Math.round(data * 1000)) })
        }
        break
      }
      case 'pause': {
        if (typeof data === 'boolean' && this.loaded && this.stateValue.status !== 'ended') {
          this.updateState({ status: data ? 'paused' : 'playing' })
          this.emit('pause', data)
        }
        break
      }
      case 'volume': {
        if (typeof data === 'number') {
          this.updateState({ volume: Math.round(data) })
        }
        break
      }
      case 'mute': {
        if (typeof data === 'boolean') {
          this.updateState({ muted: data })
        }
        break
      }
      case 'aid': {
        if (typeof data === 'number' || data === 'no') {
          this.updateState({ audioTrack: typeof data === 'number' ? data : undefined })
        }
        break
      }
      case 'sid': {
        if (typeof data === 'number' || data === 'no') {
          this.updateState({ subtitleTrack: typeof data === 'number' ? data : undefined })
        }
        break
      }
      case 'eof-reached': {
        if (data === true && !this.ended) {
          this.ended = true
          this.updateState({ status: 'ended' })
        }
        break
      }
      default:
        break
    }
  }

  private async observeProperties(): Promise<void> {
    for (const [id, name] of OBSERVED_PROPERTIES) {
      try {
        await this.request('observe_property', [id, name])
      } catch {
        // Algunas propiedades no existen en todos los archivos; no es fatal.
      }
    }
  }

  private request(command: string, args: unknown[] = [], timeoutMs = 5000): Promise<unknown> {
    if (!this.socket) {
      return Promise.reject(new Error('IPC de mpv no conectado'))
    }
    const requestId = this.nextRequestId++
    const socket = this.socket
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(requestId)
        reject(new Error(`mpv: tiempo de espera agotado en ${command}`))
      }, timeoutMs)
      this.pending.set(requestId, { resolve, reject, timer })
      // mpv espera la forma `command: [nombre, ...args]` en JSON IPC.
      socket.write(`${JSON.stringify({ command: [command, ...args], request_id: requestId })}\n`, (error) => {
        if (error) {
          clearTimeout(timer)
          this.pending.delete(requestId)
          reject(error)
        }
      })
    })
  }

  private updateState(patch: Partial<PlaybackState>): void {
    this.stateValue = { ...this.stateValue, ...patch }
    this.emit('state', this.state)
  }

  private fail(message: string): void {
    if (this.closed) return
    this.closed = true
    this.updateState({ status: 'error', error: message })
    this.emit('failed', message)
    this.cleanup()
  }

  async pause(): Promise<void> {
    await this.request('set_property', ['pause', true])
  }

  async resume(): Promise<void> {
    await this.request('set_property', ['pause', false])
  }

  async togglePause(): Promise<void> {
    await this.request('cycle', ['pause'])
  }

  async seek(positionMs: number): Promise<void> {
    const seconds = Math.max(0, positionMs) / 1000
    await this.request('seek', [seconds, 'absolute'])
    this.updateState({ positionMs: Math.max(0, Math.round(positionMs)) })
  }

  async setVolume(value: number): Promise<void> {
    const volume = Math.min(100, Math.max(0, Math.round(value)))
    await this.request('set_property', ['volume', volume])
  }

  async setMuted(muted: boolean): Promise<void> {
    await this.request('set_property', ['mute', muted])
  }

  async setAudioTrack(index: number): Promise<void> {
    await this.request('set_property', ['aid', index])
  }

  async setSubtitleTrack(index: number): Promise<void> {
    await this.request('set_property', ['sid', index])
  }

  async stop(): Promise<void> {
    if (this.closed) return
    this.stopping = true
    this.closed = true
    this.updateState({ status: 'idle' })
    await this.request('quit').catch(() => undefined)
    const child = this.process
    if (child && child.exitCode === null) {
      setTimeout(() => {
        if (child.exitCode === null) child.kill('SIGTERM')
      }, 1200).unref?.()
      setTimeout(() => {
        if (child.exitCode === null) child.kill('SIGKILL')
      }, 3000).unref?.()
    }
    this.cleanup()
  }

  private handleExit(code: number | null, signal: NodeJS.Signals | null): void {
    const wasStopping = this.stopping
    const wasEnded = this.ended || this.stateValue.status === 'ended'
    this.closed = true
    this.cleanup()

    if (wasEnded) {
      this.emit('exited', { reason: 'ended' as const, code, signal })
      return
    }
    if (wasStopping || code === 0) {
      // Cerrar la ventana de mpv o pulsar `q` es una parada normal: la UI debe
      // volver a la biblioteca sin mostrar un error.
      if (!wasStopping) {
        this.updateState({ status: 'idle' })
      }
      this.emit('exited', { reason: 'stopped' as const, code, signal })
      return
    }

    const message = `mpv terminó inesperadamente (código ${code ?? signal ?? 'desconocido'})`
    this.updateState({ status: 'error', error: message })
    this.emit('failed', message)
    this.emit('exited', { reason: 'failed' as const, code, signal })
  }

  private cleanup(): void {
    for (const pending of this.pending.values()) {
      clearTimeout(pending.timer)
      pending.reject(new Error('mpv cerrado'))
    }
    this.pending.clear()
    if (this.socket) {
      this.socket.destroy()
      this.socket = null
    }
    if (this.socketPath) {
      rmSync(this.socketPath, { force: true })
    }
  }
}
