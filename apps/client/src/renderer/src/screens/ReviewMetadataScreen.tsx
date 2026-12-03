import { useEffect, useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import type { PatchMediaInput, PatchSeriesInput, ReviewItem } from '@shared/contract'
import { useReviewMetadata } from '../lib/queries'
import { useNavigation } from '../lib/navigation'
import { Poster } from '../components/Poster'
import { BackButton, EmptyPanel, ErrorPanel, LoadingPanel, Tag } from '../components/ui'

function kindLabel(item: ReviewItem): string {
  if (item.kind === 'series') return 'Serie'
  if (item.kind === 'episode') return 'Episodio'
  return 'Película'
}

function subtitle(item: ReviewItem): string {
  if (item.kind === 'episode') {
    const code = item.season && item.episode ? `T${item.season} E${item.episode}` : 'Episodio'
    return item.year ? `${code} · ${item.year}` : code
  }
  return item.year ? String(item.year) : 'Sin año'
}

export function ReviewMetadataScreen() {
  const navigation = useNavigation()
  const queryClient = useQueryClient()
  const query = useReviewMetadata()
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [title, setTitle] = useState('')
  const [year, setYear] = useState('')
  const [tmdbId, setTmdbId] = useState('')
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState<string | null>(null)
  const [isError, setIsError] = useState(false)

  const items = useMemo(() => query.data?.items ?? [], [query.data?.items])
  const selected = useMemo(
    () => items.find((item) => item.id === selectedId) ?? items[0],
    [items, selectedId]
  )

  useEffect(() => {
    if (!selected) return
    setTitle(selected.title)
    setYear(selected.year ? String(selected.year) : '')
    setTmdbId(selected.tmdbId ? String(selected.tmdbId) : '')
  }, [selected])

  async function save(): Promise<void> {
    if (!selected || saving) return
    const trimmedTitle = title.trim()
    if (!trimmedTitle) {
      setIsError(true)
      setMessage('El título no puede estar vacío.')
      return
    }

    let parsedYear: number | undefined
    if (year.trim()) {
      const value = Number(year)
      if (!Number.isInteger(value) || value < 1888 || value > 2100) {
        setIsError(true)
        setMessage('El año debe ser un número entre 1888 y 2100.')
        return
      }
      parsedYear = value
    }

    let parsedTMDB: number | undefined
    if (tmdbId.trim()) {
      const value = Number(tmdbId)
      if (!Number.isInteger(value) || value <= 0) {
        setIsError(true)
        setMessage('El identificador de TMDB debe ser un número positivo.')
        return
      }
      parsedTMDB = value
    }

    setSaving(true)
    setMessage(null)

    const result =
      selected.kind === 'series'
        ? await window.tvstream.api.patchSeries(selected.id, {
            title: trimmedTitle,
            year: parsedYear,
            tmdbId: parsedTMDB
          } satisfies PatchSeriesInput)
        : await window.tvstream.api.patchMedia(selected.id, {
            title: trimmedTitle,
            year: parsedYear,
            ...(selected.kind === 'movie' ? { tmdbId: parsedTMDB } : {})
          } satisfies PatchMediaInput)

    if (result.ok) {
      setIsError(false)
      setMessage('Metadatos guardados. Se ha marcado como corrección manual.')
      await queryClient.invalidateQueries()
    } else {
      setIsError(true)
      setMessage(result.error.message)
    }
    setSaving(false)
  }

  if (query.isLoading) return <LoadingPanel label="Buscando metadatos pendientes…" />

  if (query.isError) {
    return (
      <ErrorPanel
        title="No se pudo cargar la revisión"
        message={query.error instanceof Error ? query.error.message : undefined}
        onRetry={() => void query.refetch()}
      />
    )
  }

  return (
    <div className="animate-fade-up space-y-7 pb-12">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <BackButton onClick={() => navigation.back()} />
          <h1 className="mt-5 text-3xl font-black tracking-tight text-white">Revisar metadatos</h1>
          <p className="mt-2 max-w-2xl text-sm leading-relaxed text-white/45">
            Corrige los títulos que TMDB no ha identificado con seguridad. Al guardar, el elemento deja de
            aparecer en esta lista y se conserva tu corrección.
          </p>
        </div>
        <Tag tone={items.length > 0 ? 'gold' : 'green'}>
          {items.length > 0
            ? `${items.length} ${items.length === 1 ? 'pendiente' : 'pendientes'}`
            : 'Todo revisado'}
        </Tag>
      </div>

      {items.length === 0 ? (
        <EmptyPanel
          title="No hay metadatos pendientes"
          message="Cuando un título necesite revisión, aparecerá aquí. También puedes lanzar un escaneo desde el servidor para volver a intentar el matching."
          action={
            <button
              type="button"
              data-focusable
              onClick={() => navigation.back()}
              className="focusable rounded-xl bg-white/[0.08] px-5 py-2.5 text-sm font-semibold text-white/80"
            >
              Volver a Ajustes
            </button>
          }
        />
      ) : null}

      {items.length > 0 ? (
        <div className="grid gap-6 xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]">
          <section className="space-y-2" aria-label="Elementos pendientes">
            {items.map((item, index) => {
              const active = selected?.id === item.id && selected?.kind === item.kind
              return (
                <button
                  key={`${item.kind}-${item.id}`}
                  type="button"
                  data-focusable
                  data-autofocus={index === 0 ? '' : undefined}
                  onClick={() => {
                    setSelectedId(item.id)
                    setMessage(null)
                    setIsError(false)
                  }}
                  className={`focusable flex w-full items-center gap-4 rounded-2xl border p-3 text-left transition-colors ${
                    active
                      ? 'border-gold-400/35 bg-gold-400/[0.08]'
                      : 'border-white/[0.06] bg-white/[0.025] hover:bg-white/[0.05]'
                  }`}
                >
                  <div className="h-20 w-14 shrink-0 overflow-hidden rounded-lg bg-ink-800">
                    <Poster title={item.title} posterUrl={item.posterUrl} rounded="rounded-lg" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Tag tone={item.kind === 'series' ? 'gold' : 'neutral'}>{kindLabel(item)}</Tag>
                      <span className="text-[13.5px] text-white/35">{subtitle(item)}</span>
                    </div>
                    <div className="mt-2 line-clamp-2 text-[17px] font-semibold leading-snug text-white/90">
                      {item.title}
                    </div>
                    <div className="mt-1 text-[13.5px] text-white/35">Pendiente de revisión</div>
                  </div>
                </button>
              )
            })}
          </section>

          {selected ? (
            <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-6">
              <div className="flex flex-wrap items-center gap-2">
                <Tag tone={selected.kind === 'series' ? 'gold' : 'neutral'}>{kindLabel(selected)}</Tag>
                <span className="text-[13.5px] text-white/35">Corrección manual</span>
              </div>
              <h2 className="mt-3 line-clamp-2 text-2xl font-bold leading-tight text-white/95">
                {selected.title}
              </h2>
              <p className="mt-2 text-sm leading-relaxed text-white/40">
                Ajusta el título y el año detectados. Si conoces el identificador de TMDB, introdúcelo para
                descargar la carátula, el fondo y la sinopsis correctos.
              </p>

              <form
                className="mt-6 space-y-4"
                onSubmit={(event) => {
                  event.preventDefault()
                  void save()
                }}
              >
                <label className="block text-[13.5px] font-semibold uppercase tracking-wider text-white/35">
                  Título
                  <input
                    data-focusable
                    value={title}
                    onChange={(event) => setTitle(event.target.value)}
                    className="focusable mt-2 w-full rounded-xl border border-white/10 bg-black/25 px-4 py-3 text-base text-white/85"
                  />
                </label>

                <label className="block text-[13.5px] font-semibold uppercase tracking-wider text-white/35">
                  Año
                  <input
                    data-focusable
                    inputMode="numeric"
                    value={year}
                    onChange={(event) => setYear(event.target.value.replace(/[^\d]/g, ''))}
                    placeholder="Sin año"
                    className="focusable mt-2 w-full rounded-xl border border-white/10 bg-black/25 px-4 py-3 text-base text-white/85 placeholder:text-white/25"
                  />
                </label>

                {selected.kind !== 'episode' ? (
                  <label className="block text-[13.5px] font-semibold uppercase tracking-wider text-white/35">
                    Identificador de TMDB
                    <input
                      data-focusable
                      inputMode="numeric"
                      value={tmdbId}
                      onChange={(event) => setTmdbId(event.target.value.replace(/[^\d]/g, ''))}
                      placeholder="Opcional"
                      className="focusable mt-2 w-full rounded-xl border border-white/10 bg-black/25 px-4 py-3 font-mono text-base text-white/85 placeholder:text-white/25"
                    />
                    <span className="mt-2 block text-[13.5px] font-normal normal-case tracking-normal text-white/30">
                      {selected.kind === 'series'
                        ? 'Al indicarlo se actualizarán también los episodios.'
                        : 'Al indicarlo se descargarán los metadatos y las imágenes de TMDB.'}
                    </span>
                  </label>
                ) : (
                  <p className="rounded-xl bg-black/20 px-4 py-3 text-[13.5px] leading-relaxed text-white/35">
                    Los episodios heredan los metadatos de su serie. Corrige la serie para actualizar todos
                    sus episodios.
                  </p>
                )}

                {message ? (
                  <div
                    className={`rounded-xl border px-4 py-3 text-sm ${
                      isError
                        ? 'border-red-400/20 bg-red-500/[0.06] text-red-200/85'
                        : 'border-emerald-400/20 bg-emerald-500/[0.06] text-emerald-200/85'
                    }`}
                  >
                    {message}
                  </div>
                ) : null}

                <button
                  type="submit"
                  data-focusable
                  disabled={saving}
                  className="focusable w-full rounded-xl bg-gold-400 px-6 py-3.5 text-sm font-bold text-black disabled:opacity-50"
                >
                  {saving ? 'Guardando…' : 'Guardar corrección'}
                </button>
              </form>
            </section>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
