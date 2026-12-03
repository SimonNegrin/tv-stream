import type { ReactNode } from 'react'

export function Spinner({ className = 'h-8 w-8' }: { className?: string }) {
  return (
    <svg className={`animate-spin text-gold-400 ${className}`} viewBox="0 0 24 24" fill="none" aria-hidden>
      <circle cx="12" cy="12" r="9" stroke="currentColor" strokeOpacity="0.2" strokeWidth="3" />
      <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" strokeWidth="3" strokeLinecap="round" />
    </svg>
  )
}

export function LoadingPanel({ label = 'Cargando biblioteca…' }: { label?: string }) {
  return (
    <div className="flex min-h-[40vh] flex-col items-center justify-center gap-4 text-white/50">
      <Spinner className="h-10 w-10" />
      <p className="text-sm tracking-wide">{label}</p>
    </div>
  )
}

export function ProgressBar({
  value,
  className = '',
  height = 'h-1.5'
}: {
  value: number
  className?: string
  height?: string
}) {
  return (
    <div className={`${height} w-full overflow-hidden rounded-full bg-white/10 ${className}`}>
      <div className="h-full rounded-full bg-gold-400 transition-[width]" style={{ width: `${value}%` }} />
    </div>
  )
}

export function EmptyPanel({
  icon,
  title,
  message,
  action
}: {
  icon?: ReactNode
  title: string
  message?: string
  action?: ReactNode
}) {
  return (
    <div className="flex min-h-[38vh] flex-col items-center justify-center rounded-3xl border border-dashed border-white/10 bg-white/[0.02] px-8 text-center">
      {icon ? <div className="mb-5 text-white/25">{icon}</div> : null}
      <h2 className="text-xl font-semibold text-white/85">{title}</h2>
      {message ? <p className="mt-2 max-w-md text-sm leading-relaxed text-white/45">{message}</p> : null}
      {action ? <div className="mt-6">{action}</div> : null}
    </div>
  )
}

export function ErrorPanel({
  title = 'No se pudo cargar esta pantalla',
  message,
  onRetry,
  retryLabel = 'Reintentar'
}: {
  title?: string
  message?: string
  onRetry?: () => void
  retryLabel?: string
}) {
  return (
    <div className="flex min-h-[38vh] flex-col items-center justify-center rounded-3xl border border-red-400/15 bg-red-500/[0.04] px-8 text-center">
      <div className="mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-red-500/15 text-red-300">
        <svg viewBox="0 0 24 24" className="h-7 w-7" fill="none" stroke="currentColor" strokeWidth="1.8">
          <path d="M12 8v5" strokeLinecap="round" />
          <circle cx="12" cy="16.5" r=".8" fill="currentColor" stroke="none" />
          <path d="M10.3 3.6 2.6 17a2 2 0 0 0 1.7 3h15.4a2 2 0 0 0 1.7-3L13.7 3.6a2 2 0 0 0-3.4 0Z" />
        </svg>
      </div>
      <h2 className="text-xl font-semibold text-white/90">{title}</h2>
      {message ? <p className="mt-2 max-w-xl text-sm leading-relaxed text-white/50">{message}</p> : null}
      {onRetry ? (
        <button
          type="button"
          data-focusable
          onClick={onRetry}
          className="focusable mt-6 rounded-xl bg-gold-400 px-5 py-2.5 text-sm font-bold text-black"
        >
          {retryLabel}
        </button>
      ) : null}
    </div>
  )
}

export function SectionHeading({
  title,
  action,
  subtitle
}: {
  title: string
  subtitle?: string
  action?: ReactNode
}) {
  return (
    <div className="mb-4 flex items-end justify-between gap-4">
      <div>
        <h2 className="text-2xl font-bold tracking-tight text-white/95">{title}</h2>
        {subtitle ? <p className="mt-1 text-sm text-white/40">{subtitle}</p> : null}
      </div>
      {action}
    </div>
  )
}

export function BackButton({ onClick, label = 'Volver' }: { onClick: () => void; label?: string }) {
  return (
    <button
      type="button"
      data-focusable
      onClick={onClick}
      className="focusable flex items-center gap-2 rounded-full bg-white/[0.06] px-4 py-2 text-sm font-semibold text-white/75 ring-1 ring-white/10 hover:bg-white/[0.1]"
    >
      <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2">
        <path d="m15 18-6-6 6-6" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      {label}
    </button>
  )
}

export function Tag({ children, tone = 'neutral' }: { children: ReactNode; tone?: 'neutral' | 'gold' | 'green' | 'red' }) {
  const tones = {
    neutral: 'bg-white/[0.06] text-white/60 ring-white/10',
    gold: 'bg-gold-400/15 text-gold-300 ring-gold-400/20',
    green: 'bg-emerald-500/15 text-emerald-300 ring-emerald-400/20',
    red: 'bg-red-500/15 text-red-300 ring-red-400/20'
  }
  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-1 text-[13.5px] font-semibold ring-1 ${tones[tone]}`}>
      {children}
    </span>
  )
}
