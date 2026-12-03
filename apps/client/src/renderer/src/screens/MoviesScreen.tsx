import { useMemo, useState } from 'react'
import type { MediaSummary } from '@shared/contract'
import { useMovies } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { useDebounced } from '../lib/useDebounced'
import { MediaCard } from '../components/MediaCard'
import { EmptyPanel, ErrorPanel, LoadingPanel, SectionHeading } from '../components/ui'
import { episodeCode } from '../lib/format'

type SortMode = 'title' | 'year' | 'duration'

function sortItems(items: MediaSummary[], mode: SortMode): MediaSummary[] {
  const sorted = [...items]
  if (mode === 'year') {
    sorted.sort((a, b) => (b.year ?? 0) - (a.year ?? 0) || a.title.localeCompare(b.title, 'es'))
  } else if (mode === 'duration') {
    sorted.sort((a, b) => (b.durationMs ?? 0) - (a.durationMs ?? 0))
  } else {
    sorted.sort((a, b) => a.title.localeCompare(b.title, 'es'))
  }
  return sorted
}

export function MoviesScreen() {
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState<SortMode>('title')
  const debounced = useDebounced(search, 250)
  const query = useMovies({ q: debounced.trim() || undefined, limit: 100 })
  const go = useNavigation((state) => state.go)

  const items = useMemo(() => sortItems(query.data?.items ?? [], sort), [query.data?.items, sort])

  return (
    <div className="animate-fade-up space-y-7 pb-10">
      <SectionHeading
        title="Películas"
        subtitle={
          query.data ? `${query.data.total} títulos en la biblioteca` : 'Explora toda la colección'
        }
      />

      <div className="flex flex-wrap items-center gap-3">
        <label className="relative min-w-[320px] flex-1">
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
            placeholder="Buscar por título…"
            className="focusable w-full rounded-xl border border-white/10 bg-white/[0.04] py-3 pl-12 pr-4 text-sm text-white placeholder:text-white/25"
          />
        </label>
        <div className="flex items-center gap-2 text-xs text-white/35">
          <span>Ordenar</span>
          <select
            data-focusable
            value={sort}
            onChange={(event) => setSort(event.target.value as SortMode)}
            className="focusable rounded-xl border border-white/10 bg-ink-850 px-3 py-3 text-sm text-white/70"
          >
            <option value="title">Título</option>
            <option value="year">Año</option>
            <option value="duration">Duración</option>
          </select>
        </div>
      </div>

      {query.isLoading ? <LoadingPanel label="Cargando películas…" /> : null}

      {query.isError ? (
        <ErrorPanel
          message={query.error instanceof Error ? query.error.message : undefined}
          onRetry={() => void query.refetch()}
        />
      ) : null}

      {!query.isLoading && !query.isError && items.length === 0 ? (
        <EmptyPanel
          title={search ? 'Sin resultados' : 'No hay películas'}
          message={
            search
              ? `No se encontró ningún título que coincida con «${search}».`
              : 'Añade archivos a la carpeta de películas y lanza un escaneo.'
          }
          action={
            search ? (
              <button
                type="button"
                data-focusable
                onClick={() => setSearch('')}
                className="focusable rounded-xl bg-white/[0.08] px-5 py-2.5 text-sm font-semibold text-white/80"
              >
                Limpiar búsqueda
              </button>
            ) : undefined
          }
        />
      ) : null}

      {items.length > 0 ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 2xl:grid-cols-6">
          {items.map((media, index) => (
            <MediaCard
              key={media.id}
              media={media}
              autoFocus={index === 0 && !search}
              subtitle={episodeCode(media.season, media.episode)}
              onActivate={() => go({ name: 'media', id: media.id })}
            />
          ))}
        </div>
      ) : null}
    </div>
  )
}
