import { useEffect } from 'react'
import { usePlayback } from '../lib/playback'

export function ToastHub() {
  const error = usePlayback((store) => store.error)
  const notice = usePlayback((store) => store.notice)
  const setError = usePlayback((store) => store.setError)
  const setNotice = usePlayback((store) => store.setNotice)
  const message = error || notice

  useEffect(() => {
    if (!message) return
    const timer = setTimeout(() => {
      setError(null)
      setNotice(null)
    }, 9000)
    return () => clearTimeout(timer)
  }, [message, setError, setNotice])

  if (!message) return null

  return (
    <div className="fixed bottom-6 left-1/2 z-[70] w-full max-w-2xl -translate-x-1/2 px-6">
      <div
        className={`flex items-start gap-3 rounded-2xl border px-5 py-4 shadow-2xl backdrop-blur-xl ${
          error
            ? 'border-red-400/25 bg-red-950/85 text-red-100'
            : 'border-emerald-400/20 bg-emerald-950/80 text-emerald-50'
        }`}
      >
        <div className={`mt-0.5 flex h-6 w-6 flex-none items-center justify-center rounded-full ${error ? 'bg-red-400/20' : 'bg-emerald-400/20'}`}>
          {error ? (
            <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M12 7v6" strokeLinecap="round" />
              <circle cx="12" cy="17" r=".8" fill="currentColor" stroke="none" />
            </svg>
          ) : (
            <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="m5 12 4 4L19 6" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          )}
        </div>
        <p className="flex-1 text-sm leading-relaxed">{message}</p>
        <button
          type="button"
          onClick={() => {
            setError(null)
            setNotice(null)
          }}
          className="rounded-full p-1 text-white/40 hover:bg-white/10 hover:text-white/80"
          aria-label="Cerrar aviso"
        >
          <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="m6 6 12 12M18 6 6 18" strokeLinecap="round" />
          </svg>
        </button>
      </div>
    </div>
  )
}
