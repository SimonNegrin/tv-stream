import { useMediaDetail } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { usePlayback } from '../lib/playback'
import { Poster } from '../components/Poster'
import { BackButton, ErrorPanel, LoadingPanel, Tag } from '../components/ui'
import {
  episodeCode,
  formatBytes,
  formatDuration,
  formatRemaining,
  languageName,
  progressPercent
} from '../lib/format'

export function MediaDetailScreen({ id }: { id: string }) {
  const query = useMediaDetail(id)
  const navigation = useNavigation()
  const play = usePlayback((state) => state.play)

  if (query.isLoading) return <LoadingPanel label="Cargando ficha…" />

  if (query.isError || !query.data) {
    return (
      <ErrorPanel
        title="No se pudo cargar el título"
        message={query.error instanceof Error ? query.error.message : undefined}
        onRetry={() => void query.refetch()}
      />
    )
  }

  const media = query.data
  const progress = media.progress
  const canResume = Boolean(progress && !progress.watched && progress.positionMs > 5000)
  const percent = progressPercent(progress?.positionMs, progress?.durationMs || media.durationMs)
  const missing = media.matchStatus === 'missing'
  const isEpisode = media.kind === 'episode'

  return (
    <div className="animate-fade-up space-y-8 pb-12">
      <BackButton onClick={() => navigation.back()} />

      <section className="relative overflow-hidden rounded-[28px] border border-white/[0.06] bg-ink-900">
        <div className="absolute inset-0">
          <Poster
            title={media.title}
            posterUrl={media.backdropUrl || media.posterUrl || media.stillUrl}
            backdrop
            rounded="rounded-none"
          />
        </div>
        <div className="absolute inset-0 bg-gradient-to-r from-ink-950 via-ink-950/90 to-ink-950/30" />
        <div className="absolute inset-0 bg-gradient-to-t from-ink-950 via-transparent to-transparent" />

        <div className="relative flex flex-col gap-8 px-9 py-8 md:flex-row md:items-end">
          <div className="hidden w-[170px] shrink-0 overflow-hidden rounded-2xl border border-white/10 shadow-2xl shadow-black/50 md:block">
            <div className="aspect-[2/3]">
              <Poster title={media.title} posterUrl={media.posterUrl || media.stillUrl} rounded="rounded-none" />
            </div>
          </div>

          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <Tag tone="gold">{isEpisode ? 'Episodio' : 'Película'}</Tag>
              {isEpisode ? <Tag>{episodeCode(media.season, media.episode)}</Tag> : null}
              {media.year ? <Tag>{media.year}</Tag> : null}
              {media.rating ? <Tag tone="gold">★ {media.rating.toFixed(1)}</Tag> : null}
              {media.progress?.watched ? <Tag tone="green">Vista</Tag> : null}
              {missing ? <Tag tone="red">Archivo no disponible</Tag> : null}
            </div>

            <h1 className="mt-4 text-balance text-4xl font-black leading-tight tracking-tight text-white">
              {media.title}
            </h1>

            <div className="mt-3 flex flex-wrap items-center gap-4 text-sm text-white/45">
              <span>{formatDuration(media.durationMs)}</span>
              {media.video?.width && media.video?.height ? (
                <span>
                  {media.video.width}×{media.video.height}
                  {media.video.codec ? ` · ${media.video.codec.toUpperCase()}` : ''}
                </span>
              ) : null}
              <span>{formatBytes(media.sizeBytes)}</span>
            </div>

            <p className="mt-5 max-w-3xl text-sm leading-relaxed text-white/55">
              {media.overview || 'Sin sinopsis disponible.'}
            </p>

            {percent > 0 && !media.progress?.watched ? (
              <div className="mt-6 max-w-md">
                <div className="flex items-center justify-between text-xs text-white/40">
                  <span>Continuar en {formatDuration(progress?.positionMs)}</span>
                  <span>{formatRemaining(progress?.positionMs ?? 0, progress?.durationMs ?? media.durationMs ?? 0)}</span>
                </div>
                <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-white/10">
                  <div className="h-full rounded-full bg-gold-400" style={{ width: `${percent}%` }} />
                </div>
              </div>
            ) : null}

            <div className="mt-7 flex flex-wrap items-center gap-3">
              <button
                type="button"
                data-focusable
                data-autofocus
                disabled={missing}
                onClick={() => void play({ mediaId: media.id, resume: true })}
                className="focusable flex items-center gap-2.5 rounded-xl bg-gold-400 px-6 py-3 text-sm font-bold text-black disabled:cursor-not-allowed disabled:opacity-40"
              >
                <svg viewBox="0 0 24 24" className="h-5 w-5" fill="currentColor">
                  <path d="M8 5.14v13.72L19 12 8 5.14Z" />
                </svg>
                {canResume ? 'Reanudar' : media.progress?.watched ? 'Volver a ver' : 'Reproducir'}
              </button>
              {canResume ? (
                <button
                  type="button"
                  data-focusable
                  onClick={() => void play({ mediaId: media.id, resume: false })}
                  className="focusable rounded-xl bg-white/[0.07] px-5 py-3 text-sm font-semibold text-white/75 ring-1 ring-white/10 hover:bg-white/[0.12]"
                >
                  Desde el principio
                </button>
              ) : null}
              {isEpisode && media.seriesId ? (
                <button
                  type="button"
                  data-focusable
                  onClick={() => navigation.go({ name: 'series-detail', id: media.seriesId as string })}
                  className="focusable rounded-xl bg-white/[0.07] px-5 py-3 text-sm font-semibold text-white/75 ring-1 ring-white/10 hover:bg-white/[0.12]"
                >
                  Ver la serie
                </button>
              ) : null}
            </div>

            {missing ? (
              <p className="mt-4 text-sm text-red-300/80">
                El archivo asociado ya no existe. Vuelve a lanzar un escaneo o revisa la carpeta de la biblioteca.
              </p>
            ) : null}
          </div>
        </div>
      </section>

      <section className="grid gap-5 lg:grid-cols-2">
        <div className="rounded-2xl border border-white/[0.06] bg-white/[0.025] p-6">
          <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/40">Pistas de audio</h2>
          <div className="mt-4 space-y-2">
            {(media.audio ?? []).length === 0 ? (
              <p className="text-sm text-white/35">Sin pistas de audio detectadas.</p>
            ) : null}
            {(media.audio ?? []).map((track) => (
              <div
                key={track.index}
                className="flex items-center justify-between gap-4 rounded-xl bg-black/20 px-4 py-3"
              >
                <div>
                  <div className="text-sm font-semibold text-white/80">
                    {track.title || languageName(track.language)}
                  </div>
                  <div className="mt-0.5 text-xs text-white/35">
                    {track.codec.toUpperCase()}
                    {track.channels ? ` · ${track.channels} canales` : ''}
                  </div>
                </div>
                <span className="rounded-md bg-white/[0.05] px-2 py-1 font-mono text-xs text-white/35">
                  #{track.index}
                </span>
              </div>
            ))}
          </div>
          <p className="mt-4 text-xs leading-relaxed text-white/30">
            mpv elige automáticamente la pista en español o inglés. Puedes cambiarla con su OSC.
          </p>
        </div>

        <div className="rounded-2xl border border-white/[0.06] bg-white/[0.025] p-6">
          <h2 className="text-sm font-bold uppercase tracking-[0.18em] text-white/40">Subtítulos</h2>
          <div className="mt-4 space-y-2">
            {(media.subtitles ?? []).length === 0 ? (
              <p className="text-sm text-white/35">Sin subtítulos disponibles.</p>
            ) : null}
            {(media.subtitles ?? []).map((track) => (
              <div
                key={`${track.source}-${track.index}`}
                className="flex items-center justify-between gap-4 rounded-xl bg-black/20 px-4 py-3"
              >
                <div>
                  <div className="text-sm font-semibold text-white/80">
                    {track.title || languageName(track.language)}
                  </div>
                  <div className="mt-0.5 text-xs text-white/35">
                    {track.source === 'external' ? 'Archivo externo' : 'Integrado'}
                    {track.format ? ` · ${track.format.toUpperCase()}` : track.codec ? ` · ${track.codec.toUpperCase()}` : ''}
                  </div>
                </div>
                <Tag tone={track.source === 'external' ? 'gold' : 'neutral'}>
                  {track.source === 'external' ? 'Externo' : 'Integrado'}
                </Tag>
              </div>
            ))}
          </div>
          <p className="mt-4 text-xs leading-relaxed text-white/30">
            Los subtítulos externos se añaden a mpv con <span className="font-mono">--sub-file</span>; los integrados los
            gestiona el propio archivo.
          </p>
        </div>
      </section>
    </div>
  )
}
