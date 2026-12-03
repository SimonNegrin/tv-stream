import { useEffect, useMemo, useState } from 'react'
import { QRCodeSVG } from 'qrcode.react'
import { useAppConfig } from '../lib/app-config'
import { usePairingCode, useSystemInfo } from '../lib/queries'
import { ErrorPanel, LoadingPanel, Tag } from '../components/ui'

function formatCountdown(totalSeconds: number): string {
  const minutes = Math.floor(totalSeconds / 60)
  const seconds = totalSeconds % 60
  return `${minutes}:${String(seconds).padStart(2, '0')}`
}

export function PairScreen() {
  const { config } = useAppConfig()
  const pairing = usePairingCode()
  const systemInfo = useSystemInfo()
  const [now, setNow] = useState(Date.now())

  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])

  const code = pairing.data
  const serverUrl = code?.serverUrl || config.serverUrl
  const clientId = code?.clientId || config.clientId
  const expiresAt = code ? new Date(code.expiresAt).getTime() : 0
  const remaining = Math.max(0, Math.floor((expiresAt - now) / 1000))
  const expired = Boolean(code) && expiresAt > 0 && remaining <= 0

  const pairingLink = useMemo(() => {
    if (!code) return ''
    const params = new URLSearchParams({
      v: '1',
      u: serverUrl,
      c: code.code,
      d: clientId
    })
    return `tvstream://pair?${params.toString()}`
  }, [code, serverUrl, clientId])

  if (pairing.isLoading) return <LoadingPanel label="Generando código de emparejamiento…" />

  if (pairing.isError || !code) {
    return (
      <ErrorPanel
        title="No se pudo generar el código"
        message={pairing.error instanceof Error ? pairing.error.message : undefined}
        onRetry={() => void pairing.refetch()}
        retryLabel="Generar otro código"
      />
    )
  }

  return (
    <div className="animate-fade-up pb-12">
      <div className="mb-7">
        <h1 className="text-3xl font-black tracking-tight text-white">Emparejar el mando</h1>
        <p className="mt-2 text-sm text-white/40">
          Escanea el código con la app Android para controlar este televisor.
        </p>
      </div>

      <div className="grid gap-6 xl:grid-cols-[420px_1fr]">
        <section className="rounded-[28px] border border-white/[0.08] bg-white/[0.03] p-7">
          <div className="rounded-2xl bg-white p-4 shadow-2xl shadow-black/50">
            <QRCodeSVG
              value={pairingLink}
              size={320}
              level="M"
              marginSize={2}
              bgColor="#ffffff"
              fgColor="#05070b"
              className="h-auto w-full"
            />
          </div>

          <div className="mt-6 text-center">
            <p className="text-[10px] font-bold uppercase tracking-[0.28em] text-white/30">Código de vinculación</p>
            <div className="mt-2 font-mono text-4xl font-bold tracking-[0.28em] text-white">
              {code.code.slice(0, 3)} {code.code.slice(3)}
            </div>
            <div className="mt-3 flex items-center justify-center gap-2">
              <Tag tone={expired ? 'red' : 'gold'}>
                {expired ? 'Código caducado' : `Válido ${formatCountdown(remaining)}`}
              </Tag>
            </div>
          </div>

          <button
            type="button"
            data-focusable
            data-autofocus
            onClick={() => void pairing.refetch()}
            className="focusable mt-6 w-full rounded-xl bg-gold-400 px-5 py-3 text-sm font-bold text-black"
          >
            Generar otro código
          </button>
          <p className="mt-3 text-center text-[11px] text-white/30">
            El código caduca a los 5 minutos y solo puede usarse una vez.
          </p>
        </section>

        <div className="space-y-6">
          <section className="rounded-[28px] border border-white/[0.07] bg-white/[0.025] p-7">
            <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Cómo emparejar</h2>
            <ol className="mt-5 space-y-4">
              {[
                'Abre la app TV-Stream Remote en el móvil Android.',
                'Pulsa «Escanear QR» y apunta al código de esta pantalla.',
                'Confirma el televisor y espera a que aparezca como conectado.',
                'A partir de ahí podrás navegar, reproducir y encender el equipo.'
              ].map((step, index) => (
                <li key={step} className="flex gap-4">
                  <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-gold-400/15 text-xs font-bold text-gold-300 ring-1 ring-gold-400/20">
                    {index + 1}
                  </span>
                  <span className="pt-0.5 text-sm leading-relaxed text-white/55">{step}</span>
                </li>
              ))}
            </ol>
            <div className="mt-6 rounded-xl bg-black/25 px-4 py-3">
              <div className="text-[10px] font-semibold uppercase tracking-wider text-white/30">Enlace del QR</div>
              <div className="mt-1 break-all font-mono text-[11px] leading-relaxed text-white/45">{pairingLink}</div>
            </div>
          </section>

          <section className="rounded-[28px] border border-white/[0.07] bg-white/[0.025] p-7">
            <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/45">Datos del equipo</h2>
            <div className="mt-5 grid gap-3 sm:grid-cols-2">
              <div className="rounded-xl bg-black/20 px-4 py-3">
                <div className="text-[10px] uppercase tracking-wider text-white/30">Equipo</div>
                <div className="mt-1 text-sm font-semibold text-white/75">{systemInfo.data?.hostname ?? '—'}</div>
              </div>
              <div className="rounded-xl bg-black/20 px-4 py-3">
                <div className="text-[10px] uppercase tracking-wider text-white/30">Servidor</div>
                <div className="mt-1 break-all font-mono text-xs text-white/60">{serverUrl}</div>
              </div>
              <div className="rounded-xl bg-black/20 px-4 py-3">
                <div className="text-[10px] uppercase tracking-wider text-white/30">Direcciones</div>
                <div className="mt-1 font-mono text-xs text-white/60">
                  {systemInfo.data?.addresses?.join(', ') ?? '—'}
                </div>
              </div>
              <div className="rounded-xl bg-black/20 px-4 py-3">
                <div className="text-[10px] uppercase tracking-wider text-white/30">Client ID</div>
                <div className="mt-1 break-all font-mono text-[11px] text-white/60">{clientId}</div>
              </div>
            </div>
            <p className="mt-4 text-xs leading-relaxed text-white/30">
              El mando usará {systemInfo.data?.broadcast ? `el broadcast ${systemInfo.data.broadcast}` : 'la red local'} para
              el Wake-on-LAN en la Fase 4.
            </p>
          </section>
        </div>
      </div>
    </div>
  )
}
