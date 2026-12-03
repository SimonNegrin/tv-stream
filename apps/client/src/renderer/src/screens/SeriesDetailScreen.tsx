import { useEffect, useMemo, useState } from 'react'
import { useSeriesDetail } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { usePlayback } from '../lib/playback'
import { Poster } from '../components/Poster'
import { BackButton, ErrorPanel, LoadingPanel, Tag } from '../components/ui'
import { episodeCode, formatDuration, progressPercent } from '../lib/format'

export function SeriesDetailScreen({ id }: { id: string }) {
  const query = useSeriesDetail(id)
  const navigation = useNavigation()
  const play = usePlayback((state) => state.play)
  const [seasonNumber, setSeasonNumber] = useState<number | null>(null)

  const seasons = query.data?.seasons ?? []
  const currentSeason = useMemo(() => {
    if (seasonNumber !== null) {
      return seasons.find((season) => season.number === seasonNumber) ?? seasons[0]
    }
    return seasons[0]
  }, [seasonNumber, seasons])

  useEffect(() => {
    if (seasonNumber === null && seasons.length > 0) {
      setSeasonNumber(seasons[0]?.number ?? null)
    }
  }, [seasonNumber, seasons])

  if (query.isLoading) return <LoadingPanel label="Cargando serie…" />

  if (query.isError || !query.data) {
    return (
      <ErrorPanel
        title="No se pudo cargar la serie"
        message={query.error instanceof Error ? query.error.message : undefined}
        onRetry={() => void query.refetch()}
      />
    )
  }

  const series = query.data
  const episodes = currentSeason?.episodes ?? []

  return (
    <div className="animate-fade-up space-y-8 pb-10">
      <BackButton onClick={() => navigation.back()} />

      <section className="relative overflow-hidden rounded-[28px] border border-white/[0.06] bg-ink-900">
        <div className="absolute inset-0">
          <Poster title={series.title} posterUrl={series.backdropUrl || series.posterUrl} backdrop rounded="rounded-none" />
        </div>
        <div className="absolute inset-0 bg-gradient-to-r from-ink-950 via-ink-950/88 to-ink-950/25" />
        <div className="absolute inset-0 bg-gradient-to-t from-ink-950 via-transparent to-transparent" />
        <div className="relative flex min-h-[300px] max-w-4xl flex-col justify-end px-9 py-8">
          <h1 className="text-4xl font-black tracking-tight text-white">{series.title}</h1>
          <div className="mt-3 flex flex-wrap items-center gap-2">
            {series.year ? <Tag>{series.year}</Tag> : null}
            {series.rating ? <Tag tone="gold">★ {series.rating.toFixed(1)}</Tag> : null}
            <Tag tone="gold">
              {series.episodeCount} {series.episodeCount === 1 ? 'episodio' : 'episodios'}
            </Tag>
            <Tag>{seasons.length} {seasons.length === 1 ? 'temporada' : 'temporadas'}</Tag>
          </div>
          <p className="mt-4 max-w-3xl text-sm leading-relaxed text-white/55">
            {series.overview || 'Sin sinopsis disponible.'}
          </p>
        </div>
      </section>

      {seasons.length > 1 ? (
        <div className="no-scrollbar flex gap-2 overflow-x-auto pb-1">
          {seasons.map((season) => {
            const active = season.number === currentSeason?.number
            return (
              <button
                key={season.number}
                type="button"
                data-focusable
                onClick={() => setSeasonNumber(season.number)}
                className={`focusable shrink-0 rounded-xl px-5 py-2.5 text-sm font-semibold ${
                  active
                    ? 'bg-gold-400 text-black'
                    : 'bg-white/[0.05] text-white/55 ring-1 ring-white/10 hover:bg-white/[0.09] hover:text-white/80'
                }`}
              >
                Temporada {season.number}
              </button>
            )
          })}
        </div>
      ) : null}

      <section className="space-y-3">
        <div className="flex items-end justify-between">
          <h2 className="text-xl font-bold text-white/90">Temporada {currentSeason?.number ?? 1}</h2>
          <span className="text-xs text-white/35">
            {episodes.length} {episodes.length === 1 ? 'episodio' : 'episodios'}
          </span>
        </div>

        {episodes.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-white/10 px-6 py-10 text-center text-sm text-white/40">
            No hay episodios en esta temporada.
          </div>
        ) : null}

        <div className="space-y-2">
          {episodes.map((episode, index) => {
            const percent = progressPercent(
              episode.progress?.positionMs,
              episode.progress?.durationMs || episode.durationMs
            )
            return (
              <div
                key={episode.id}
                className="group flex items-center gap-3 rounded-2xl border border-white/[0.05] bg-white/[0.025] p-2.5 pl-4 transition-colors hover:bg-white/[0.05]"
              >
                <div className="w-14 shrink-0 text-center text-xs font-bold tracking-wide text-white/30">
                  {episodeCode(undefined, episode.episode) || String(index + 1).padStart(2, '0')}
                </div>
                <button
                  type="button"
                  data-focusable
                  data-autofocus={index === 0 ? '' : undefined}
                  onClick={() => navigation.go({ name: 'media', id: episode.id })}
                  className="focusable flex flex-1 items-center gap-4 rounded-xl px-2 py-2 text-left"
                >
                  <div className="flex h-14 w-24 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-ink-800">
                    <Poster title={episode.title} posterUrl={episode.stillUrl || episode.posterUrl} rounded="rounded-lg" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span className="truncate text-sm font-semibold text-white/90">{episode.title}</span>
                      {episode.progress?.watched ? <Tag tone="green">Vista</Tag> : null}
                    </div>
                    <div className="mt-1 flex items-center gap-3 text-xs text-white/40">
                      <span>{formatDuration(episode.durationMs)}</span>
                      {episode.matchStatus === 'missing' ? <span className="text-red-300">No disponible</span> : null}
                    </div>
                    {percent > 0 && !episode.progress?.watched ? (
                      <div className="mt-2 max-w-sm">
                        <div className="h-1 overflow-hidden rounded-full bg-white/10">
                          <div className="h-full rounded-full bg-gold-400" style={{ width: `${percent}%` }} />
                        </div>
                      </div>
                    ) : null}
                  </div>
                </button>
                <button
                  type="button"
                  data-focusable
                  aria-label={`Reproducir ${episode.title}`}
                  disabled={episode.matchStatus === 'missing'}
                  onClick={() => void play({ mediaId: episode.id })}
                  className="focusable flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-white/[0.06] text-white/60 ring-1 ring-white/10 hover:bg-gold-400 hover:text-black disabled:opacity-30"
                >
                  <svg viewBox="0 0 24 24" className="ml-0.5 h-4 w-4" fill="currentColor">
                    <path d="M8 5.14v13.72L19 12 8 5.14Z" />
                  </svg>
                </button>
              </div>
            )
          })}
        </div>
      </section>
    </div>
  )
}
