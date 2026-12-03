import { useEffect } from 'react'
import { formatDuration, progressPercent } from '../lib/format'
import { isPlaybackActive, usePlayback } from '../lib/playback'

export function PlaybackOverlay() {
  const state = usePlayback((store) => store.state)
  const setState = usePlayback((store) => store.setState)
  const setError = usePlayback((store) => store.setError)
  const active = isPlaybackActive(state)

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent): void {
      if (!active) return
      if (event.key === ' ' || event.key.toLowerCase() === 'k') {
        event.preventDefault()
        void window.tvstream.playback.toggle().then((result) => {
          if (result.ok) setState(result.data)
        })
      }
      if (event.key === 'Escape') {
        void window.tvstream.playback.stop().then((result) => {
          if (result.ok) setState(result.data)
        })
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [active, setState])

  if (!active) return null

  const percent = progressPercent(state.positionMs, state.durationMs)
  const modeLabel = state.mode === 'embedded' ? 'mpv incrustado' : 'mpv en ventana completa'

  async function run(action: () => Promise<{ ok: boolean; data?: typeof state; error?: { message: string } }>) {
    const result = await action()
    if (result.ok && result.data) setState(result.data)
    if (!result.ok && result.error) setError(result.error.message)
  }

  return (
    <div className="fixed inset-0 z-50 flex flex-col bg-black">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(900px_500px_at_50%_-10%,rgba(237,182,79,0.16),transparent_60%)]" />
      <div className="relative flex flex-1 flex-col items-center justify-center gap-8 px-16">
        <div className="text-center">
          <p className="text-xs font-bold uppercase tracking-[0.35em] text-gold-400/80">Reproduciendo</p>
          <h1 className="mt-4 max-w-4xl text-balance text-4xl font-bold tracking-tight text-white">{state.title || 'Título'}</h1>
          <p className="mt-3 text-sm text-white/40">{modeLabel}</p>
        </div>

        <div className="flex w-full max-w-2xl flex-col items-center gap-3">
          <div className="h-1.5 w-full overflow-hidden rounded-full bg-white/10">
            <div className="h-full rounded-full bg-gold-400" style={{ width: `${percent}%` }} />
          </div>
          <div className="flex w-full justify-between text-xs tabular-nums text-white/45">
            <span>{formatDuration(state.positionMs)}</span>
            <span>{state.durationMs ? formatDuration(state.durationMs) : 'Cargando…'}</span>
          </div>
        </div>

        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={() => void run(() => window.tvstream.playback.seek({ deltaMs: -10000 }))}
            className="rounded-full bg-white/[0.06] px-5 py-3 text-sm font-semibold text-white/70 ring-1 ring-white/10 hover:bg-white/10"
          >
            −10 s
          </button>
          <button
            type="button"
            onClick={() =>
              void run(() =>
                state.status === 'paused' ? window.tvstream.playback.resume() : window.tvstream.playback.pause()
              )
            }
            className="flex h-16 w-16 items-center justify-center rounded-full bg-gold-400 text-black shadow-xl shadow-gold-500/20 hover:brightness-105"
          >
            {state.status === 'paused' ? (
              <svg viewBox="0 0 24 24" className="ml-1 h-7 w-7" fill="currentColor">
                <path d="M8 5.14v13.72L19 12 8 5.14Z" />
              </svg>
            ) : (
              <svg viewBox="0 0 24 24" className="h-7 w-7" fill="currentColor">
                <path d="M7 5h3.5v14H7zM13.5 5H17v14h-3.5z" />
              </svg>
            )}
          </button>
          <button
            type="button"
            onClick={() => void run(() => window.tvstream.playback.seek({ deltaMs: 10000 }))}
            className="rounded-full bg-white/[0.06] px-5 py-3 text-sm font-semibold text-white/70 ring-1 ring-white/10 hover:bg-white/10"
          >
            +10 s
          </button>
        </div>

        <button
          type="button"
          onClick={() => void run(() => window.tvstream.playback.stop())}
          className="text-sm font-semibold text-white/40 hover:text-white/75"
        >
          Detener y volver a la biblioteca
        </button>

        <p className="text-xs text-white/25">
          {state.mode === 'embedded'
            ? 'Espacio: pausa · ← →: retroceder/avanzar · Esc: detener'
            : 'Usa los controles de mpv o pulsa q para cerrar el reproductor'}
        </p>
      </div>
    </div>
  )
}
