import { useAppConfig } from '../lib/app-config'
import { goRoot } from '../lib/navigation'
import { Spinner } from './ui'

interface ConnectionScreenProps {
  error?: string
  retrying: boolean
  onRetry: () => void
}

export function ConnectionScreen({ error, retrying, onRetry }: ConnectionScreenProps) {
  const { config } = useAppConfig()

  return (
    <div className="relative flex h-full w-full flex-col items-center justify-center overflow-hidden px-10">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(900px_500px_at_50%_0%,rgba(237,182,79,0.12),transparent_60%)]" />
      <div className="pointer-events-none absolute left-1/2 top-1/2 h-[520px] w-[520px] -translate-x-1/2 -translate-y-1/2 rounded-full border border-white/[0.04]" />
      <div className="pointer-events-none absolute left-1/2 top-1/2 h-[720px] w-[720px] -translate-x-1/2 -translate-y-1/2 rounded-full border border-white/[0.03]" />

      <div className="relative flex max-w-2xl flex-col items-center text-center">
        <div className="mb-7 flex h-20 w-20 items-center justify-center rounded-3xl bg-white/[0.05] ring-1 ring-white/10">
          <svg viewBox="0 0 24 24" className="h-9 w-9 text-red-300" fill="none" stroke="currentColor" strokeWidth="1.7">
            <path d="M8.5 8.5a5 5 0 0 1 7 7M6.4 6.4A8.5 8.5 0 0 1 19.6 18M4.4 4.4l15.2 15.2" strokeLinecap="round" />
            <circle cx="12" cy="12" r="1.5" fill="currentColor" stroke="none" />
          </svg>
        </div>

        <p className="text-xs font-bold uppercase tracking-[0.35em] text-gold-400/80">TV-Stream</p>
        <h1 className="mt-4 text-4xl font-bold tracking-tight text-white">Sin conexión con el servidor</h1>
        <p className="mt-4 text-base leading-relaxed text-white/50">
          Comprueba que el servicio <span className="font-semibold text-white/75">tvstreamd</span> está en marcha y que la
          dirección es correcta.
        </p>

        <div className="mt-7 w-full rounded-2xl border border-white/10 bg-black/25 px-5 py-4 font-mono text-sm text-white/60">
          {config.serverUrl}
        </div>

        {error ? (
          <p className="mt-4 max-w-xl rounded-xl border border-red-400/15 bg-red-500/[0.06] px-4 py-3 text-sm text-red-200/80">
            {error}
          </p>
        ) : null}

        <div className="mt-9 flex items-center gap-3">
          <button
            type="button"
            data-focusable
            data-autofocus
            onClick={onRetry}
            className="focusable flex items-center gap-2.5 rounded-xl bg-gold-400 px-6 py-3 text-sm font-bold text-black"
          >
            {retrying ? <Spinner className="h-4 w-4 text-black" /> : null}
            Reintentar ahora
          </button>
          <button
            type="button"
            data-focusable
            onClick={() => goRoot({ name: 'settings' })}
            className="focusable rounded-xl bg-white/[0.06] px-6 py-3 text-sm font-semibold text-white/75 ring-1 ring-white/10 hover:bg-white/[0.1]"
          >
            Abrir ajustes
          </button>
        </div>

        <p className="mt-6 text-xs text-white/30">El reintento es automático cada 15 segundos.</p>
      </div>
    </div>
  )
}
