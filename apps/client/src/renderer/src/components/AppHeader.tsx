import { useEffect, useState, type ReactNode } from 'react'
import { useAppConfig } from '../lib/app-config'
import { formatClock, formatLongDate } from '../lib/format'
import { goRoot, useNavigation, type Route } from '../lib/navigation'

interface NavItem {
  label: string
  route: Route
  icon: ReactNode
  matches: string[]
}

const iconClass = 'h-[18px] w-[18px]'

const NAV_ITEMS: NavItem[] = [
  {
    label: 'Inicio',
    route: { name: 'home' },
    matches: ['home'],
    icon: (
      <svg viewBox="0 0 24 24" className={iconClass} fill="none" stroke="currentColor" strokeWidth="1.8">
        <path d="m3 10.8 9-7 9 7M5.5 9.5V20h13V9.5" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    )
  },
  {
    label: 'Películas',
    route: { name: 'movies' },
    matches: ['movies'],
    icon: (
      <svg viewBox="0 0 24 24" className={iconClass} fill="none" stroke="currentColor" strokeWidth="1.8">
        <rect x="3" y="5" width="18" height="14" rx="2.2" />
        <path d="M7 5v14M17 5v14M3 9.5h4M3 14.5h4M17 9.5h4M17 14.5h4" />
      </svg>
    )
  },
  {
    label: 'Series',
    route: { name: 'series' },
    matches: ['series', 'series-detail'],
    icon: (
      <svg viewBox="0 0 24 24" className={iconClass} fill="none" stroke="currentColor" strokeWidth="1.8">
        <rect x="3" y="7" width="18" height="13" rx="2.2" />
        <path d="M8 3.5 12 7l4-3.5M8 12h5M8 15.5h8" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    )
  },
  {
    label: 'Emparejar',
    route: { name: 'pair' },
    matches: ['pair'],
    icon: (
      <svg viewBox="0 0 24 24" className={iconClass} fill="none" stroke="currentColor" strokeWidth="1.8">
        <path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4z" />
        <path d="M14 14h2v2h-2zM18 14h2v2h-2zM14 18h2v2h-2zM18 18h2v2h-2z" fill="currentColor" stroke="none" />
      </svg>
    )
  },
  {
    label: 'Ajustes',
    route: { name: 'settings' },
    matches: ['settings'],
    icon: (
      <svg viewBox="0 0 24 24" className={iconClass} fill="none" stroke="currentColor" strokeWidth="1.8">
        <circle cx="12" cy="12" r="3" />
        <path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.36a1.7 1.7 0 0 0-1 .64 1.7 1.7 0 0 0-.36 1.06V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 8.6 19.3a1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.24 15a1.7 1.7 0 0 0-.64-1A1.7 1.7 0 0 0 2.54 13H2.4a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.1 8.6a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 8.6 4.24a1.7 1.7 0 0 0 1-.64A1.7 1.7 0 0 0 10 2.54V2.4a2 2 0 1 1 4 0v.09A1.7 1.7 0 0 0 15.4 4.1a1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.76 8.6c.16.38.38.72.64 1 .28.28.64.46 1.06.46h.14a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.56 1Z" />
      </svg>
    )
  }
]

export function AppHeader({ healthy }: { healthy: boolean | undefined }) {
  const route = useNavigation((state) => state.route)
  const { config } = useAppConfig()
  const [now, setNow] = useState(() => new Date())

  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), 30000)
    return () => clearInterval(timer)
  }, [])

  const activeKey = route.name === 'series-detail' ? 'series' : route.name

  return (
    <header className="relative z-40 flex flex-none items-center gap-6 border-b border-white/[0.06] bg-ink-950/70 px-7 py-4 backdrop-blur-xl">
      <button
        type="button"
        data-focusable
        onClick={() => goRoot({ name: 'home' })}
        className="focusable flex items-center gap-3 rounded-xl pr-2 text-left"
      >
        <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-gold-400 text-black shadow-lg shadow-gold-500/20">
          <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2">
            <rect x="3" y="5" width="18" height="13" rx="2.4" />
            <path d="m10 9 5 3-5 3V9Z" fill="currentColor" stroke="none" />
            <path d="M8 21h8" strokeLinecap="round" />
          </svg>
        </span>
        <span>
          <span className="block text-sm font-black uppercase tracking-[0.22em] text-white/95">TV-Stream</span>
          <span className="block text-[10px] font-medium uppercase tracking-[0.18em] text-white/30">
            Biblioteca local
          </span>
        </span>
      </button>

      <nav className="flex flex-1 items-center gap-1.5">
        {NAV_ITEMS.map((item) => {
          const active = item.matches.includes(activeKey)
          return (
            <button
              key={item.label}
              type="button"
              data-focusable
              onClick={() => goRoot(item.route)}
              className={`focusable flex items-center gap-2 rounded-xl px-3.5 py-2.5 text-[13px] font-semibold ${
                active
                  ? 'bg-white/[0.09] text-white ring-1 ring-white/10'
                  : 'text-white/45 hover:bg-white/[0.05] hover:text-white/80'
              }`}
            >
              {item.icon}
              {item.label}
            </button>
          )
        })}
      </nav>

      <div className="flex items-center gap-5">
        <div className="text-right">
          <div className="text-sm font-semibold tabular-nums text-white/85">{formatClock(now)}</div>
          <div className="text-[10px] uppercase tracking-wider text-white/35">{formatLongDate(now)}</div>
        </div>
        <div
          className="flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5"
          title={config.serverUrl}
        >
          <span
            className={`h-2 w-2 rounded-full ${
              healthy === undefined
                ? 'bg-white/25'
                : healthy
                  ? 'bg-emerald-400 shadow-[0_0_12px_rgba(52,211,153,0.7)]'
                  : 'bg-red-400 shadow-[0_0_12px_rgba(248,113,113,0.6)]'
            }`}
          />
          <span className="text-[10px] font-semibold uppercase tracking-wider text-white/50">
            {healthy === undefined ? 'Conectando' : healthy ? 'Servidor' : 'Sin servidor'}
          </span>
        </div>
      </div>
    </header>
  )
}
