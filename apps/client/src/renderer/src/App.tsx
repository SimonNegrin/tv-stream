import { useCallback, useEffect, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import type { ClientConfig } from '@shared/contract'
import { AppConfigProvider } from './lib/app-config'
import { useHealth } from './lib/queries'
import { routeKey, useNavigation } from './lib/navigation'
import { useKeyboardNavigation, applyNavigation } from './lib/useKeyboardFocus'
import { isPlaybackActive, usePlayback } from './lib/playback'
import { unwrap } from './lib/bridge'
import { AppHeader } from './components/AppHeader'
import { ConnectionScreen } from './components/ConnectionScreen'
import { PlaybackOverlay } from './components/PlaybackOverlay'
import { ToastHub } from './components/ToastHub'
import { Spinner } from './components/ui'
import { HomeScreen } from './screens/HomeScreen'
import { MoviesScreen } from './screens/MoviesScreen'
import { SeriesScreen } from './screens/SeriesScreen'
import { SeriesDetailScreen } from './screens/SeriesDetailScreen'
import { MediaDetailScreen } from './screens/MediaDetailScreen'
import { SettingsScreen } from './screens/SettingsScreen'
import { ReviewMetadataScreen } from './screens/ReviewMetadataScreen'
import { PairScreen } from './screens/PairScreen'

function BootScreen({ message }: { message?: string }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-6">
      <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-gold-400 text-black shadow-2xl shadow-gold-500/20">
        <svg viewBox="0 0 24 24" className="h-8 w-8" fill="none" stroke="currentColor" strokeWidth="2">
          <rect x="3" y="5" width="18" height="13" rx="2.4" />
          <path d="m10 9 5 3-5 3V9Z" fill="currentColor" stroke="none" />
          <path d="M8 21h8" strokeLinecap="round" />
        </svg>
      </div>
      <div className="text-center">
        <h1 className="text-lg font-bold tracking-[0.22em] text-white/90">TV-STREAM</h1>
        <p className="mt-2 text-sm text-white/35">{message || 'Iniciando el cliente…'}</p>
      </div>
      {!message ? <Spinner /> : null}
    </div>
  )
}

export default function App() {
  const queryClient = useQueryClient()
  const [config, setConfig] = useState<ClientConfig | null>(null)
  const [bootError, setBootError] = useState<string | null>(null)
  const route = useNavigation((state) => state.route)
  const health = useHealth()
  const setPlaybackState = usePlayback((state) => state.setState)
  const setPlaybackError = usePlayback((state) => state.setError)
  const setNotice = usePlayback((state) => state.setNotice)

  useKeyboardNavigation()

  useEffect(() => {
    let cancelled = false
    window.tvstream.config
      .get()
      .then((result) => {
        if (cancelled) return
        setConfig(unwrap(result))
      })
      .catch((error: unknown) => {
        if (cancelled) return
        setBootError(error instanceof Error ? error.message : 'No se pudo cargar la configuración')
      })
    return () => {
      cancelled = true
    }
  }, [])

  const updateConfig = useCallback(
    (next: ClientConfig) => {
      if (config?.serverUrl !== next.serverUrl) {
        queryClient.clear()
      }
      setConfig(next)
    },
    [config?.serverUrl, queryClient]
  )

  useEffect(() => {
    if (!config) return
    let cancelled = false

    void window.tvstream.playback.getState().then((result) => {
      if (!cancelled && result.ok) setPlaybackState(result.data)
    })

    const unsubscribe = window.tvstream.playback.onState((state) => {
      const previous = usePlayback.getState().state
      const wasActive = isPlaybackActive(previous)
      setPlaybackState(state)

      if (wasActive && !isPlaybackActive(state)) {
        void queryClient.invalidateQueries({ queryKey: ['continue'] })
        void queryClient.invalidateQueries({ queryKey: ['recent'] })
        void queryClient.invalidateQueries({ queryKey: ['media'] })
        void queryClient.invalidateQueries({ queryKey: ['movies'] })
        void queryClient.invalidateQueries({ queryKey: ['series'] })

        if (state.status === 'ended') {
          setNotice('Reproducción finalizada')
        } else if (state.status === 'error') {
          setPlaybackError(state.error || 'La reproducción se interrumpió')
        } else if (previous.status !== 'error') {
          setNotice('Reproducción detenida')
        }
      }
    })

    const unsubscribeNav = window.tvstream.control.onNav((action) => applyNavigation(action))

    return () => {
      cancelled = true
      unsubscribe()
      unsubscribeNav()
    }
  }, [config, queryClient, setNotice, setPlaybackError, setPlaybackState])

  useEffect(() => {
    document.getElementById('tvstream-content')?.scrollTo({ top: 0, behavior: 'auto' })
  }, [routeKey(route)])

  if (!config) {
    return <BootScreen message={bootError || undefined} />
  }

  const healthError =
    health.data && !health.data.healthy
      ? health.data.error?.message
      : health.error instanceof Error
        ? health.error.message
        : undefined

  const connectionPending = health.isLoading && !health.data
  const showConnection =
    !connectionPending && !health.data?.healthy && route.name !== 'settings'

  function screen() {
    switch (route.name) {
      case 'home':
        return <HomeScreen />
      case 'movies':
        return <MoviesScreen />
      case 'series':
        return <SeriesScreen />
      case 'series-detail':
        return <SeriesDetailScreen id={route.id} />
      case 'media':
        return <MediaDetailScreen id={route.id} />
      case 'settings':
        return <SettingsScreen />
      case 'review':
        return <ReviewMetadataScreen />
      case 'pair':
        return <PairScreen />
      default:
        return <HomeScreen />
    }
  }

  return (
    <AppConfigProvider config={config} setConfig={updateConfig}>
      <div className="relative flex h-full flex-col overflow-hidden">
        {connectionPending && route.name !== 'settings' ? (
          <BootScreen message="Conectando con el servidor…" />
        ) : showConnection ? (
          <ConnectionScreen
            error={healthError}
            retrying={health.isFetching}
            onRetry={() => void health.refetch()}
          />
        ) : (
          <>
            <AppHeader healthy={health.data?.healthy} />
            <main id="tvstream-content" className="relative flex-1 overflow-y-auto px-8 pb-10 pt-7">
              <div className="mx-auto h-full w-full max-w-[1600px]">{screen()}</div>
            </main>
          </>
        )}

        <PlaybackOverlay />
        <ToastHub />
      </div>
    </AppConfigProvider>
  )
}
