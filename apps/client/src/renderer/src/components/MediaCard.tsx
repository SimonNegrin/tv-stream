import type { MediaSummary } from '@shared/contract'
import { episodeCode, formatDuration, progressPercent } from '../lib/format'
import { Poster } from './Poster'

interface MediaCardProps {
  media: MediaSummary
  onActivate: () => void
  autoFocus?: boolean
  subtitle?: string
}

export function MediaCard({ media, onActivate, autoFocus, subtitle }: MediaCardProps) {
  const progress = media.progress
  const percent = progressPercent(progress?.positionMs, progress?.durationMs || media.durationMs)
  const code = episodeCode(media.season, media.episode)
  const missing = media.matchStatus === 'missing'

  return (
    <button
      type="button"
      data-focusable
      data-autofocus={autoFocus ? '' : undefined}
      onClick={onActivate}
      className="focusable group relative w-full rounded-2xl bg-ink-850 text-left ring-1 ring-white/5 hover:bg-ink-800"
    >
      <div className="relative aspect-[2/3] overflow-hidden rounded-2xl bg-ink-800">
        <Poster title={media.title} posterUrl={media.posterUrl || media.stillUrl} />
        <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/4 to-transparent opacity-80" />

        {percent > 0 && !progress?.watched ? (
          <div className="absolute inset-x-0 bottom-0 h-1.5 bg-black/60">
            <div className="h-full bg-gold-400" style={{ width: `${percent}%` }} />
          </div>
        ) : null}

        <div className="absolute left-3 top-3 flex items-center gap-2">
          {code ? (
            <span className="rounded-lg bg-black/65 px-2 py-1 text-xs font-bold tracking-wide text-white/90 backdrop-blur">
              {code}
            </span>
          ) : null}
          {progress?.watched ? (
            <span className="rounded-lg bg-emerald-500/80 px-2 py-1 text-xs font-bold uppercase tracking-wide text-white">
              Vista
            </span>
          ) : null}
          {missing ? (
            <span className="rounded-lg bg-red-600/85 px-2 py-1 text-xs font-bold uppercase tracking-wide text-white">
              No disponible
            </span>
          ) : null}
        </div>
      </div>

      <div className="px-3 pb-3 pt-2.5">
        <div className="line-clamp-2 text-[17px] font-semibold leading-snug text-white/95">
          {media.title}
        </div>
        <div className="mt-1 flex items-center gap-2 text-xs text-white/45">
          {media.year ? <span>{media.year}</span> : null}
          {media.durationMs ? <span>{formatDuration(media.durationMs)}</span> : null}
          {subtitle ? <span className="truncate">{subtitle}</span> : null}
        </div>
      </div>
    </button>
  )
}
