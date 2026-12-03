import type {
  ClientError,
  ContinueList,
  HealthBody,
  LibraryQuery,
  MediaDetail,
  MediaList,
  PairingCode,
  PatchMediaInput,
  PatchSeriesInput,
  PutProgressInput,
  ReviewList,
  SeriesDetail,
  SeriesList,
  SystemInfo
} from '../shared/contract'

export class ApiError extends Error {
  readonly status: number
  readonly title: string
  readonly detail: string

  constructor(status: number, title: string, detail: string) {
    super(detail || title)
    this.name = 'ApiError'
    this.status = status
    this.title = title
    this.detail = detail
  }
}

export function toClientError(error: unknown): ClientError {
  if (error instanceof ApiError) {
    return {
      code: error.status === 404 ? 'not_found' : 'http',
      status: error.status,
      message: error.detail || error.title || 'Error del servidor'
    }
  }
  if (error instanceof Error) {
    const message = error.name === 'TimeoutError' ? 'El servidor no responde' : error.message
    return { code: 'network', message }
  }
  return { code: 'unknown', message: 'Error desconocido' }
}

export function normalizeServerUrl(input: string): string {
  const trimmed = input.trim()
  if (!trimmed) {
    throw new Error('La URL del servidor no puede estar vacía')
  }
  const withScheme = /^[a-z][a-z0-9+.-]*:\/\//i.test(trimmed) ? trimmed : `http://${trimmed}`
  let url: URL
  try {
    url = new URL(withScheme)
  } catch {
    throw new Error('La URL del servidor no es válida')
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw new Error('El servidor debe usar http o https')
  }
  const path = url.pathname.replace(/\/+$/, '')
  return `${url.origin}${path}`
}

function isLoopback(url: string): boolean {
  try {
    const host = new URL(url).hostname.toLowerCase()
    return host === '127.0.0.1' || host === 'localhost' || host === '::1' || host === '[::1]'
  } catch {
    return false
  }
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Record<string, string | number | boolean | undefined>
  timeoutMs?: number
  auth?: boolean
}

export interface ServerApiOptions {
  serverUrl: string
  token?: string
  deviceName?: string
  onToken?: (token: string | undefined) => void
}

/** Cliente REST tipado contra el servidor local. El token nunca sale del proceso main. */
export class ServerApi {
  private serverUrl: string
  private token?: string
  private readonly deviceName: string
  private readonly onToken?: (token: string | undefined) => void

  constructor(options: ServerApiOptions) {
    this.serverUrl = normalizeServerUrl(options.serverUrl)
    this.token = options.token
    this.deviceName = options.deviceName || 'TV'
    this.onToken = options.onToken
  }

  get baseUrl(): string {
    return this.serverUrl
  }

  configure(serverUrl: string, token?: string): void {
    this.serverUrl = normalizeServerUrl(serverUrl)
    this.token = token
  }

  setToken(token: string | undefined): void {
    this.token = token
    this.onToken?.(token)
  }

  hasToken(): boolean {
    return Boolean(this.token)
  }

  getToken(): string | undefined {
    return this.token
  }

  resolveUrl(path: string): string {
    return new URL(path, `${this.serverUrl}/`).toString()
  }

  async health(): Promise<HealthBody> {
    return this.request<HealthBody>('/health', { timeoutMs: 4000, auth: false })
  }

  async bootstrap(): Promise<void> {
    if (!isLoopback(this.serverUrl)) {
      throw new ApiError(403, 'forbidden', 'El alta automática solo funciona desde localhost')
    }
    const body = await this.request<{ token: string }>(
      '/api/v1/clients/bootstrap',
      { method: 'POST', body: { name: this.deviceName }, timeoutMs: 8000, auth: false },
      0
    )
    this.setToken(body.token)
  }

  async ensureToken(): Promise<void> {
    if (this.token) return
    try {
      await this.bootstrap()
    } catch {
      // auth.enabled=false en desarrollo: el servidor funciona sin token.
    }
  }

  async listMovies(query: LibraryQuery = {}): Promise<MediaList> {
    return this.request<MediaList>('/api/v1/library/movies', { query: { ...query } })
  }

  async listSeries(query: LibraryQuery = {}): Promise<SeriesList> {
    return this.request<SeriesList>('/api/v1/library/series', { query: { ...query } })
  }

  async getSeries(id: string): Promise<SeriesDetail> {
    return this.request<SeriesDetail>(`/api/v1/library/series/${encodeURIComponent(id)}`, {})
  }

  async recent(limit = 20): Promise<MediaList> {
    return this.request<MediaList>('/api/v1/library/recent', { query: { limit } })
  }

  async continueWatching(limit = 20): Promise<ContinueList> {
    return this.request<ContinueList>('/api/v1/library/continue', { query: { limit } })
  }

  async getMedia(id: string): Promise<MediaDetail> {
    return this.request<MediaDetail>(`/api/v1/media/${encodeURIComponent(id)}`, {})
  }

  async reviewMetadata(): Promise<ReviewList> {
    return this.request<ReviewList>('/api/v1/library/review', { query: { limit: 100 } })
  }

  async patchMedia(id: string, input: PatchMediaInput): Promise<MediaDetail> {
    return this.request<MediaDetail>(`/api/v1/media/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: input,
      timeoutMs: 60000
    })
  }

  async patchSeries(id: string, input: PatchSeriesInput): Promise<SeriesDetail> {
    return this.request<SeriesDetail>(`/api/v1/library/series/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: input,
      timeoutMs: 90000
    })
  }

  async putProgress(id: string, body: PutProgressInput): Promise<void> {
    await this.request<void>(`/api/v1/media/${encodeURIComponent(id)}/progress`, {
      method: 'PUT',
      body,
      timeoutMs: 5000
    })
  }

  async systemInfo(): Promise<SystemInfo> {
    return this.request<SystemInfo>('/api/v1/system/info', {})
  }

  async createPairingCode(clientId: string): Promise<PairingCode> {
    return this.request<PairingCode>('/api/v1/pairing/code', {
      method: 'POST',
      body: { clientId }
    })
  }

  private async request<T>(path: string, options: RequestOptions, authAttempts = 1): Promise<T> {
    try {
      return await this.requestOnce<T>(path, options)
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 401 || authAttempts <= 0) {
        throw error
      }
      // Token caducado o servidor con auth recién activada: se pide uno nuevo
      // solo si el servidor es local. En LAN no se puede hacer bootstrap.
      this.token = undefined
      this.onToken?.(undefined)
      if (!isLoopback(this.serverUrl)) throw error
      await this.bootstrap()
      return this.request<T>(path, options, authAttempts - 1)
    }
  }

  private async requestOnce<T>(path: string, options: RequestOptions): Promise<T> {
    const url = new URL(path, `${this.serverUrl}/`)
    if (options.query) {
      for (const [key, value] of Object.entries(options.query)) {
        if (value !== undefined && value !== '') {
          url.searchParams.set(key, String(value))
        }
      }
    }

    const headers: Record<string, string> = { Accept: 'application/json' }
    if (options.auth !== false && this.token) {
      headers.Authorization = `Bearer ${this.token}`
    }
    if (options.body !== undefined) {
      headers['Content-Type'] = 'application/json'
    }

    let response: Response
    try {
      response = await fetch(url, {
        method: options.method || 'GET',
        headers,
        body: options.body === undefined ? undefined : JSON.stringify(options.body),
        signal: AbortSignal.timeout(options.timeoutMs ?? 15000)
      })
    } catch (error) {
      if (error instanceof Error && (error.name === 'TimeoutError' || error.name === 'AbortError')) {
        throw new ApiError(0, 'timeout', 'El servidor no responde')
      }
      throw new ApiError(
        0,
        'network',
        error instanceof Error ? `No se puede conectar con el servidor: ${error.message}` : 'No se puede conectar con el servidor'
      )
    }

    const text = await response.text()
    if (!response.ok) {
      let title = response.statusText || 'error'
      let detail = text
      if (text) {
        try {
          const parsed = JSON.parse(text) as { title?: string; detail?: string }
          title = parsed.title || title
          detail = parsed.detail || detail
        } catch {
          // Respuesta no JSON: se conserva el texto.
        }
      }
      throw new ApiError(response.status, title, detail || `HTTP ${response.status}`)
    }

    if (response.status === 204 || !text) {
      return undefined as T
    }
    try {
      return JSON.parse(text) as T
    } catch {
      throw new ApiError(response.status, 'invalid_json', 'El servidor devolvió una respuesta no válida')
    }
  }
}
