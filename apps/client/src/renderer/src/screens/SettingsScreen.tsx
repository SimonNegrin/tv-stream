import { useEffect, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useAppConfig } from '../lib/app-config'
import { useNavigation } from '../lib/navigation'
import { useHealth, useMpvDiagnostics, useReviewMetadata, useSystemInfo } from '../lib/queries'
import { LoadingPanel, Tag } from '../components/ui'

const PLATFORM_LABELS: Record<string, string> = {
  darwin: 'macOS',
  linux: 'Linux',
  win32: 'Windows'
}

export function SettingsScreen() {
  const { config, setConfig } = useAppConfig()
  const queryClient = useQueryClient()
  const health = useHealth()
  const systemInfo = useSystemInfo()
  const mpv = useMpvDiagnostics()
  const review = useReviewMetadata()
  const go = useNavigation((state) => state.go)
  const pendingMetadata = review.data?.total ?? 0
  const [serverUrl, setServerUrl] = useState(config.serverUrl)
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState<string | null>(null)
  const [isError, setIsError] = useState(false)
  const [tokenBusy, setTokenBusy] = useState(false)

  useEffect(() => {
    setServerUrl(config.serverUrl)
  }, [config.serverUrl])

  async function save(): Promise<void> {
    setSaving(true)
    setMessage(null)
    const result = await window.tvstream.config.setServerUrl(serverUrl.trim())
    if (!result.ok) {
      setIsError(true)
      setMessage(result.error.message)
      setSaving(false)
      return
    }
    setConfig(result.data)
    setServerUrl(result.data.serverUrl)
    await queryClient.invalidateQueries()
    const check = await window.tvstream.api.checkConnection()
    if (check.ok && check.data.healthy) {
      setIsError(false)
      setMessage(`Conectado con ${check.data.serverUrl}`)
    } else {
      setIsError(true)
      setMessage(
        check.ok
          ? check.data.error?.message || 'No se pudo comprobar la conexión'
          : check.error.message
      )
    }
    setSaving(false)
  }

  async function regenerateToken(): Promise<void> {
    setTokenBusy(true)
    setMessage(null)
    const result = await window.tvstream.config.regenerateToken()
    if (result.ok) {
      setConfig(result.data)
      setIsError(false)
      setMessage('Token de cliente regenerado correctamente')
      await queryClient.invalidateQueries()
    } else {
      setIsError(true)
      setMessage(result.error.message)
    }
    setTokenBusy(false)
  }

  async function copyClientId(): Promise<void> {
    try {
      await navigator.clipboard.writeText(config.clientId)
      setMessage('Identificador de cliente copiado')
      setIsError(false)
    } catch {
      setMessage('No se pudo copiar el identificador')
      setIsError(true)
    }
  }

  return (
    <div className="animate-fade-up space-y-8 pb-12">
      <div>
        <h1 className="text-3xl font-black tracking-tight text-white">Ajustes</h1>
        <p className="mt-2 text-sm text-white/40">Conexión, reproducción y diagnóstico del equipo.</p>
      </div>

      {message ? (
        <div
          className={`rounded-xl border px-4 py-3 text-sm ${
            isError
              ? 'border-red-400/20 bg-red-500/[0.06] text-red-200/85'
              : 'border-emerald-400/20 bg-emerald-500/[0.06] text-emerald-200/85'
          }`}
        >
          {message}
        </div>
      ) : null}

      <div className="grid gap-5 xl:grid-cols-2">
        <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Servidor</h2>
            <Tag tone={health.data?.healthy ? 'green' : 'red'}>
              {health.data?.healthy ? 'Conectado' : 'Sin conexión'}
            </Tag>
          </div>
          <label className="mt-5 block text-xs font-semibold uppercase tracking-wider text-white/35">
            Dirección del servidor
            <input
              data-focusable
              data-autofocus
              value={serverUrl}
              onChange={(event) => setServerUrl(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') void save()
              }}
              spellCheck={false}
              className="focusable mt-2 w-full rounded-xl border border-white/10 bg-black/25 px-4 py-3 font-mono text-sm text-white/80"
            />
          </label>
          <div className="mt-4 flex flex-wrap items-center gap-3">
            <button
              type="button"
              data-focusable
              onClick={() => void save()}
              disabled={saving}
              className="focusable rounded-xl bg-gold-400 px-5 py-2.5 text-sm font-bold text-black disabled:opacity-50"
            >
              {saving ? 'Guardando…' : 'Guardar y probar'}
            </button>
            <button
              type="button"
              data-focusable
              onClick={() => void health.refetch()}
              className="focusable rounded-xl bg-white/[0.06] px-5 py-2.5 text-sm font-semibold text-white/70 ring-1 ring-white/10 hover:bg-white/[0.1]"
            >
              Comprobar ahora
            </button>
          </div>
          <div className="mt-5 space-y-2 border-t border-white/[0.06] pt-4 text-xs text-white/35">
            <div className="flex justify-between gap-4">
              <span>Servidor</span>
              <span className="text-right text-white/55">{systemInfo.data?.hostname ?? '—'}</span>
            </div>
            <div className="flex justify-between gap-4">
              <span>Direcciones</span>
              <span className="text-right font-mono text-white/55">
                {systemInfo.data?.addresses?.join(', ') ?? '—'}
              </span>
            </div>
            <div className="flex justify-between gap-4">
              <span>Versión del servidor</span>
              <span className="text-right font-mono text-white/55">{systemInfo.data?.version ?? '—'}</span>
            </div>
            <div className="flex justify-between gap-4">
              <span>Estado</span>
              <span className="text-right text-white/55">
                {health.isError
                  ? health.error instanceof Error
                    ? health.error.message
                    : 'Sin conexión'
                  : health.data?.healthy
                    ? 'Operativo'
                    : 'Comprobando…'}
              </span>
            </div>
          </div>
        </section>

        <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Reproducción</h2>
            <button
              type="button"
              data-focusable
              onClick={() => void mpv.refetch()}
              className="focusable rounded-lg px-2.5 py-1.5 text-xs font-semibold text-white/40 hover:bg-white/[0.06] hover:text-white/75"
            >
              Actualizar
            </button>
          </div>

          {mpv.isLoading ? <div className="mt-5"><LoadingPanel label="Consultando mpv…" /></div> : null}

          {!mpv.isLoading ? (
            <div className="mt-5 space-y-3">
              <div className="flex items-center justify-between rounded-xl bg-black/20 px-4 py-3">
                <span className="text-sm text-white/50">mpv</span>
                <Tag tone={mpv.data?.available ? 'green' : 'red'}>
                  {mpv.data?.available ? `Disponible · ${mpv.data.version}` : 'No disponible'}
                </Tag>
              </div>
              <div className="flex items-center justify-between rounded-xl bg-black/20 px-4 py-3">
                <span className="text-sm text-white/50">Modo de reproducción</span>
                <span className="text-right text-sm font-semibold text-white/75">
                  {mpv.data?.mode === 'embedded' ? 'Incrustado (--wid)' : 'Ventana propia'}
                </span>
              </div>
              <div className="flex items-center justify-between rounded-xl bg-black/20 px-4 py-3">
                <span className="text-sm text-white/50">Plataforma</span>
                <span className="text-right text-sm font-semibold text-white/75">
                  {PLATFORM_LABELS[config.platform] ?? config.platform}
                </span>
              </div>
              <div className="flex items-center justify-between rounded-xl bg-black/20 px-4 py-3">
                <span className="text-sm text-white/50">Binario</span>
                <span className="max-w-[60%] truncate text-right font-mono text-xs text-white/55">
                  {mpv.data?.binary ?? 'mpv'}
                </span>
              </div>
              {mpv.data?.error ? (
                <p className="rounded-xl border border-red-400/15 bg-red-500/[0.05] px-4 py-3 text-xs text-red-200/75">
                  {mpv.data.error}
                </p>
              ) : (
                <p className="text-xs leading-relaxed text-white/30">{mpv.data?.note}</p>
              )}
              {mpv.data?.wayland ? (
                <p className="text-xs leading-relaxed text-amber-200/50">
                  Sesión Wayland detectada: Electron se fuerza a XWayland para poder usar --wid.
                </p>
              ) : null}
            </div>
          ) : null}
        </section>

        <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
          <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Emparejamiento</h2>
          <p className="mt-3 text-xs leading-relaxed text-white/35">
            El identificador de este televisor se conserva entre arranques. El futuro mando Android lo recibirá al
            escanear el QR.
          </p>
          <div className="mt-4 rounded-xl bg-black/25 px-4 py-3">
            <div className="text-xs font-semibold uppercase tracking-wider text-white/30">Client ID</div>
            <div className="mt-1 break-all font-mono text-xs text-white/60">{config.clientId}</div>
          </div>
          <div className="mt-3 flex items-center justify-between rounded-xl bg-black/20 px-4 py-3">
            <span className="text-sm text-white/50">Token de acceso</span>
            <Tag tone={config.tokenConfigured ? 'green' : 'neutral'}>
              {config.tokenConfigured ? 'Configurado' : 'Sin token'}
            </Tag>
          </div>
          <div className="mt-4 flex flex-wrap gap-2">
            <button
              type="button"
              data-focusable
              onClick={() => void copyClientId()}
              className="focusable rounded-xl bg-white/[0.06] px-4 py-2.5 text-xs font-semibold text-white/65 ring-1 ring-white/10 hover:bg-white/[0.1]"
            >
              Copiar Client ID
            </button>
            <button
              type="button"
              data-focusable
              onClick={() => void regenerateToken()}
              disabled={tokenBusy}
              className="focusable rounded-xl bg-white/[0.06] px-4 py-2.5 text-xs font-semibold text-white/65 ring-1 ring-white/10 hover:bg-white/[0.1] disabled:opacity-40"
            >
              {tokenBusy ? 'Regenerando…' : 'Regenerar token'}
            </button>
          </div>
        </section>

        <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
          <div className="flex items-center justify-between gap-4">
            <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Metadatos</h2>
            <Tag tone={pendingMetadata > 0 ? 'gold' : 'green'}>
              {pendingMetadata > 0 ? `${pendingMetadata} pendientes` : 'Al día'}
            </Tag>
          </div>
          <p className="mt-3 text-sm leading-relaxed text-white/40">
            Revisa los títulos que TMDB no ha identificado con seguridad y corrige el título, el año o el
            identificador de TMDB.
          </p>
          <button
            type="button"
            data-focusable
            onClick={() => go({ name: 'review' })}
            className="focusable mt-5 w-full rounded-xl bg-white/[0.07] px-5 py-3 text-sm font-semibold text-white/80 ring-1 ring-white/10 hover:bg-white/[0.11]"
          >
            Revisar metadatos
          </button>
        </section>

        <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
          <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Acerca de</h2>
          <dl className="mt-5 space-y-3 text-sm">
            <div className="flex justify-between gap-4 border-b border-white/[0.05] pb-3">
              <dt className="text-white/40">Cliente</dt>
              <dd className="font-mono text-white/70">TV-Stream {config.version}</dd>
            </div>
            <div className="flex justify-between gap-4 border-b border-white/[0.05] pb-3">
              <dt className="text-white/40">Plataforma</dt>
              <dd className="text-white/70">{PLATFORM_LABELS[config.platform] ?? config.platform}</dd>
            </div>
            <div className="flex justify-between gap-4 border-b border-white/[0.05] pb-3">
              <dt className="text-white/40">URL configurada</dt>
              <dd className="font-mono text-white/70">{config.serverUrl}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-white/40">Fase</dt>
              <dd className="text-white/70">Fase 3 · Metadatos</dd>
            </div>
          </dl>
          <p className="mt-5 text-xs leading-relaxed text-white/30">
            El control remoto por WebSocket llegará en la Fase 4. Este cliente ya expone el módulo de comandos
            play/pause/seek/stop/nav para conectarlo al hub del servidor.
          </p>
        </section>
      </div>
    </div>
  )
}
