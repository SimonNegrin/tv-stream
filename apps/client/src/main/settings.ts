import { randomUUID } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import type { ClientConfig } from '../shared/contract'
import { normalizeServerUrl } from './api'

interface SettingsData {
  serverUrl: string
  clientId: string
  token?: string
}

const DEFAULT_SERVER_URL = process.env.TVSTREAM_SERVER_URL || 'http://127.0.0.1:8080'

export class SettingsStore {
  readonly path: string
  private data: SettingsData

  constructor(userDataDir: string) {
    this.path = join(userDataDir, 'client.json')
    this.data = this.load()
  }

  private load(): SettingsData {
    let parsed: Partial<SettingsData> = {}
    if (existsSync(this.path)) {
      try {
        parsed = JSON.parse(readFileSync(this.path, 'utf8')) as Partial<SettingsData>
      } catch {
        parsed = {}
      }
    }

    const data: SettingsData = {
      serverUrl: DEFAULT_SERVER_URL,
      clientId: randomUUID()
    }
    if (parsed.serverUrl) {
      try {
        data.serverUrl = normalizeServerUrl(parsed.serverUrl)
      } catch {
        data.serverUrl = DEFAULT_SERVER_URL
      }
    }
    if (parsed.clientId) {
      data.clientId = parsed.clientId
    }
    if (parsed.token) {
      data.token = parsed.token
    }

    this.data = data
    if (!existsSync(this.path)) {
      this.save()
    }
    return data
  }

  private save(): void {
    mkdirSync(dirname(this.path), { recursive: true })
    const tmp = `${this.path}.tmp`
    writeFileSync(tmp, `${JSON.stringify(this.data, null, 2)}\n`, { mode: 0o600 })
    renameSync(tmp, this.path)
  }

  get serverUrl(): string {
    return this.data.serverUrl
  }

  get clientId(): string {
    return this.data.clientId
  }

  get token(): string | undefined {
    return this.data.token
  }

  setServerUrl(raw: string): void {
    const serverUrl = normalizeServerUrl(raw)
    if (serverUrl !== this.data.serverUrl) {
      this.data.serverUrl = serverUrl
      this.data.token = undefined
      this.save()
    }
  }

  setToken(token: string | undefined): void {
    if (this.data.token === token) return
    this.data.token = token
    this.save()
  }

  view(version: string, platform: string): ClientConfig {
    return {
      serverUrl: this.data.serverUrl,
      clientId: this.data.clientId,
      version,
      platform,
      tokenConfigured: Boolean(this.data.token)
    }
  }
}
