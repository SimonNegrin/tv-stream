import { useEffect, useState } from 'react'
import { initials } from '../lib/format'
import { useServerAsset } from '../lib/app-config'

interface PosterProps {
  title: string
  posterUrl?: string
  backdrop?: boolean
  className?: string
  rounded?: string
}

function hueFor(title: string): number {
  let hash = 0
  for (let index = 0; index < title.length; index++) {
    hash = (hash * 31 + title.charCodeAt(index)) % 360
  }
  return hash
}

export function Poster({
  title,
  posterUrl,
  backdrop = false,
  className = '',
  rounded = 'rounded-2xl'
}: PosterProps) {
  const src = useServerAsset(posterUrl)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    setFailed(false)
  }, [src])

  if (src && !failed) {
    return (
      <img
        src={src}
        alt={title}
        draggable={false}
        onError={() => setFailed(true)}
        className={`h-full w-full object-cover ${rounded} ${className}`}
      />
    )
  }

  const hue = hueFor(title)

  if (backdrop) {
    return (
      <div
        className={`relative flex h-full w-full items-center justify-center overflow-hidden ${rounded} ${className}`}
        style={{
          background: `linear-gradient(145deg, hsl(${hue} 42% 22%), hsl(${(hue + 45) % 360} 35% 10%))`
        }}
      >
        <span className="text-[9rem] font-black leading-none tracking-tighter text-white/[0.08]">
          {initials(title) || 'TV'}
        </span>
        <div className="absolute inset-x-0 top-0 flex items-center gap-2 p-4 text-[10px] font-semibold uppercase tracking-[0.24em] text-white/30">
          <span className="h-1.5 w-1.5 rounded-full bg-gold-400/70" />
          TV-Stream
        </div>
      </div>
    )
  }

  return (
    <div
      className={`flex h-full w-full flex-col justify-between overflow-hidden ${rounded} ${className}`}
      style={{
        background: `linear-gradient(145deg, hsl(${hue} 42% 22%), hsl(${(hue + 45) % 360} 35% 10%))`
      }}
    >
      <div className="flex items-center gap-2 p-4 text-[10px] font-semibold uppercase tracking-[0.24em] text-white/45">
        <span className="h-1.5 w-1.5 rounded-full bg-gold-400" />
        TV-Stream
      </div>
      <div className="px-5 pb-5">
        <div className="text-4xl font-bold leading-none tracking-tight text-white/80">
          {initials(title) || 'TV'}
        </div>
        <div className="mt-3 text-sm font-semibold text-white/70 clamp-2">{title}</div>
      </div>
    </div>
  )
}
