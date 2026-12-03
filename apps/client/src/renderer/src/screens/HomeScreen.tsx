import type { MediaSummary } from '@shared/contract'
import { useContinueWatching, useRecent } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { usePlayback } from '../lib/playback'
import { ContinueCard } from '../components/ContinueCard'
import { MediaCard } from '../components/MediaCard'
import { Poster } from '../components/Poster'
import { EmptyPanel, ErrorPanel, LoadingPanel, SectionHeading } from '../components/ui'
import { formatDuration, progressPercent } from '../lib/format'

export function HomeScreen() {
  const continueQuery = useContinueWatching(20)
  const recentQuery = useRecent(24)
  const go = useNavigation((state) => state.go)
  const play = usePlayback((state) => state.play)

  const continueItems = continueQuery.data?.items ?? []
  const recentItems = recentQuery.data?.items ?? []
  const hero: MediaSummary | undefined = recentItems[0]

  if (continueQuery.isLoading || recentQuery.isLoading) {
    return <LoadingPanel label="Cargando la biblioteca…" />
  }

  if (recentQuery.isError) {
    return (
      <ErrorPanel
        message={recentQuery.error instanceof Error ? recentQuery.error.message : undefined}
        onRetry={() => void recentQuery.refetch()}
      />
    )
  }

  if (!hero) {
    return (
      <EmptyPanel
        title="La biblioteca está vacía"
        message="Añade películas o series a las carpetas configuradas y lanza un escaneo desde el servidor."
      />
    )
  }

  const heroPercent = progressPercent(hero.progress?.positionMs, hero.progress?.durationMs || hero.durationMs)

  return (
    <div className="animate-fade-up space-y-12 pb-10">
      <section className="relative overflow-hidden rounded-[28px] border border-white/[0.06] bg-ink-900">
        <div className="absolute inset-0">
          <Poster
            title={hero.title}
            posterUrl={hero.backdropUrl || hero.posterUrl || hero.stillUrl}
            backdrop
            rounded="rounded-none"
          />
        </div>
        <div className="absolute inset-0 bg-gradient-to-r from-ink-950 via-ink-950/85 to-ink-950/20" />
        <div className="absolute inset-0 bg-gradient-to-t from-ink-950 via-transparent to-transparent" />

        <div className="relative flex min-h-[360px] max-w-3xl flex-col justify-end px-10 py-9">
          <div className="mb-4 flex items-center gap-2">
            <span className="rounded-full bg-gold-400/15 px-3 py-1 text-xs font-bold uppercase tracking-[0.2em] text-gold-300 ring-1 ring-gold-400/20">
              {hero.kind === 'episode' ? 'Último episodio' : 'Añadido recientemente'}
            </span>
            {hero.matchStatus === 'missing' ? (
              <span className="rounded-full bg-red-500/15 px-3 py-1 text-xs font-bold uppercase tracking-[0.2em] text-red-300 ring-1 ring-red-400/20">
                No disponible
              </span>
            ) : null}
          </div>
          <h1 className="text-balance text-5xl font-black leading-[1.02] tracking-tight text-white">{hero.title}</h1>
          <div className="mt-4 flex items-center gap-3 text-sm text-white/50">
            {hero.year ? <span>{hero.year}</span> : null}
            {hero.season ? (
              <span>
                Temporada {hero.season} · Episodio {hero.episode}
              </span>
            ) : null}
            {hero.durationMs ? <span>{formatDuration(hero.durationMs)}</span> : null}
          </div>
          {heroPercent > 0 && !hero.progress?.watched ? (
            <div className="mt-5 max-w-md">
              <div className="h-1.5 overflow-hidden rounded-full bg-white/15">
                <div className="h-full rounded-full bg-gold-400" style={{ width: `${heroPercent}%` }} />
              </div>
              <p className="mt-2 text-xs text-white/40">Continuar en {formatDuration(hero.progress?.positionMs)}</p>
            </div>
          ) : null}

          <div className="mt-7 flex items-center gap-3">
            <button
              type="button"
              data-focusable
              onClick={() => void play({ mediaId: hero.id })}
              disabled={hero.matchStatus === 'missing'}
              className="focusable flex items-center gap-2.5 rounded-xl bg-gold-400 px-6 py-3 text-sm font-bold text-black disabled:cursor-not-allowed disabled:opacity-40"
            >
              <svg viewBox="0 0 24 24" className="h-5 w-5" fill="currentColor">
                <path d="M8 5.14v13.72L19 12 8 5.14Z" />
              </svg>
              {heroPercent > 0 && !hero.progress?.watched ? 'Reanudar' : 'Reproducir'}
            </button>
            <button
              type="button"
              data-focusable
              onClick={() => go({ name: 'media', id: hero.id })}
              className="focusable rounded-xl bg-white/[0.08] px-6 py-3 text-sm font-semibold text-white/85 ring-1 ring-white/10 hover:bg-white/[0.13]"
            >
              Ver ficha
            </button>
          </div>
        </div>
      </section>

      {continueItems.length > 0 ? (
        <section>
          <SectionHeading
            title="Continuar viendo"
            subtitle="Retoma justo donde lo dejaste"
            action={
              <button
                type="button"
                data-focusable
                onClick={() => go({ name: 'movies' })}
                className="focusable rounded-lg px-3 py-1.5 text-xs font-semibold text-white/40 hover:bg-white/[0.06] hover:text-white/75"
              >
                Ver biblioteca
              </button>
            }
          />
          <div className="no-scrollbar -mx-1 flex gap-4 overflow-x-auto px-1 pb-3 pt-1">
            {continueItems.map((item, index) => (
              <ContinueCard
                key={item.media.id}
                item={item}
                autoFocus={index === 0}
                onActivate={() => void play({ mediaId: item.media.id })}
              />
            ))}
          </div>
        </section>
      ) : null}

      <section>
        <SectionHeading
          title="Añadidos recientemente"
          subtitle={`${recentItems.length} títulos en la biblioteca`}
          action={
            <div className="flex gap-2">
              <button
                type="button"
                data-focusable
                onClick={() => go({ name: 'movies' })}
                className="focusable rounded-lg bg-white/[0.05] px-3 py-1.5 text-xs font-semibold text-white/50 hover:bg-white/[0.09] hover:text-white/80"
              >
                Películas
              </button>
              <button
                type="button"
                data-focusable
                onClick={() => go({ name: 'series' })}
                className="focusable rounded-lg bg-white/[0.05] px-3 py-1.5 text-xs font-semibold text-white/50 hover:bg-white/[0.09] hover:text-white/80"
              >
                Series
              </button>
            </div>
          }
        />
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 2xl:grid-cols-6">
          {recentItems.map((media, index) => (
            <MediaCard
              key={media.id}
              media={media}
              autoFocus={continueItems.length === 0 && index === 0}
              onActivate={() => go({ name: 'media', id: media.id })}
              subtitle={media.season ? `T${media.season} E${media.episode}` : undefined}
            />
          ))}
        </div>
      </section>
    </div>
  )
}
