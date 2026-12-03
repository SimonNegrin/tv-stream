import { useMemo, useState } from 'react'
import type { SeriesSummary } from '@shared/contract'
import { useSeries } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { useDebounced } from '../lib/useDebounced'
import { Poster } from '../components/Poster'
import { EmptyPanel, ErrorPanel, LoadingPanel, SectionHeading } from '../components/ui'

function SeriesCard({
  series,
  onActivate,
  autoFocus
}: {
  series: SeriesSummary
  onActivate: () => void
  autoFocus?: boolean
}) {
  return (
    <button
      type="button"
      data-focusable
      data-autofocus={autoFocus ? '' : undefined}
      onClick={onActivate}
      className="focusable group w-full rounded-2xl bg-ink-850 text-left ring-1 ring-white/5 hover:bg-ink-800"
    >
      <div className="relative aspect-[2/3] overflow-hidden rounded-2xl bg-ink-800">
        <Poster title={series.title} posterUrl={series.posterUrl} />
        <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/5 to-transparent" />
        <span className="absolute left-3 top-3 rounded-lg bg-black/65 px-2 py-1 text-xs font-bold text-white/85 backdrop-blur">
          {series.episodeCount} {series.episodeCount === 1 ? 'episodio' : 'episodios'}
        </span>
      </div>
      <div className="px-3 pb-3 pt-2.5">
        <div className="line-clamp-2 text-[17px] font-semibold leading-snug text-white/95">{series.title}</div>
        <div className="mt-1 text-xs text-white/45">
          {series.year ?? 'Sin año'}
          {series.rating ? ` · ★ ${series.rating.toFixed(1)}` : ''}
        </div>
      </div>
    </button>
  )
}

export function SeriesScreen() {
  const [search, setSearch] = useState('')
  const debounced = useDebounced(search, 250)
  const query = useSeries({ q: debounced.trim() || undefined, limit: 100 })
  const go = useNavigation((state) => state.go)
  const items = useMemo(() => query.data?.items ?? [], [query.data?.items])

  return (
    <div className="animate-fade-up space-y-7 pb-10">
      <SectionHeading
        title="Series"
        subtitle={query.data ? `${query.data.total} series en la biblioteca` : 'Temporadas y episodios'}
      />

      <label className="relative block max-w-xl">
        <span className="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-white/30">
          <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8">
            <circle cx="11" cy="11" r="6.5" />
            <path d="m16 16 4.2 4.2" strokeLinecap="round" />
          </svg>
        </span>
        <input
          data-focusable
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder="Buscar series…"
          className="focusable w-full rounded-xl border border-white/10 bg-white/[0.04] py-3 pl-12 pr-4 text-sm text-white placeholder:text-white/25"
        />
      </label>

      {query.isLoading ? <LoadingPanel label="Cargando series…" /> : null}

      {query.isError ? (
        <ErrorPanel
          message={query.error instanceof Error ? query.error.message : undefined}
          onRetry={() => void query.refetch()}
        />
      ) : null}

      {!query.isLoading && !query.isError && items.length === 0 ? (
        <EmptyPanel
          title={search ? 'Sin resultados' : 'No hay series'}
          message={
            search
              ? `No se encontró ninguna serie que coincida con «${search}».`
              : 'Añade carpetas con episodios y lanza un escaneo.'
          }
        />
      ) : null}

      {items.length > 0 ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 2xl:grid-cols-6">
          {items.map((series, index) => (
            <SeriesCard
              key={series.id}
              series={series}
              autoFocus={index === 0 && !search}
              onActivate={() => go({ name: 'series-detail', id: series.id })}
            />
          ))}
        </div>
      ) : null}
    </div>
  )
}
