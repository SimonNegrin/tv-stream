import type { ContinueItem } from '@shared/contract'
import { formatRemaining, progressPercent } from '../lib/format'
import { Poster } from './Poster'

interface ContinueCardProps {
  item: ContinueItem
  onActivate: () => void
  autoFocus?: boolean
}

export function ContinueCard({ item, onActivate, autoFocus }: ContinueCardProps) {
  const percent = progressPercent(item.positionMs, item.durationMs)
  return (
    <button
      type="button"
      data-focusable
      data-autofocus={autoFocus ? '' : undefined}
      onClick={onActivate}
      className="focusable group relative w-[340px] shrink-0 overflow-hidden rounded-2xl bg-ink-850 text-left ring-1 ring-white/5 hover:bg-ink-800"
    >
      <div className="relative aspect-video overflow-hidden">
        <Poster
          title={item.media.title}
          posterUrl={item.media.backdropUrl || item.media.posterUrl || item.media.stillUrl}
          backdrop
          rounded="rounded-none"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-black/95 via-black/25 to-transparent" />
        <div className="absolute bottom-0 left-0 right-0 p-4">
          <div className="text-lg font-semibold leading-tight text-white">{item.media.title}</div>
          <div className="mt-1 text-xs text-white/60">{formatRemaining(item.positionMs, item.durationMs)}</div>
        </div>
        <div className="absolute right-3 top-3 flex h-10 w-10 items-center justify-center rounded-full bg-gold-400 text-black shadow-lg shadow-black/30">
          <svg viewBox="0 0 24 24" className="ml-0.5 h-5 w-5" fill="currentColor" aria-hidden>
            <path d="M8 5.14v13.72L19 12 8 5.14Z" />
          </svg>
        </div>
      </div>
      <div className="h-1.5 w-full bg-white/10">
        <div className="h-full bg-gold-400" style={{ width: `${percent}%` }} />
      </div>
    </button>
  )
}
