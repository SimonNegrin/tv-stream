import { useQuery } from '@tanstack/react-query'
import type { LibraryQuery } from '@shared/contract'
import { unwrap } from './bridge'

export const queryKeys = {
  health: ['health'] as const,
  systemInfo: ['system-info'] as const,
  movies: (query: LibraryQuery) => ['movies', query] as const,
  series: (query: LibraryQuery) => ['series', query] as const,
  seriesDetail: (id: string) => ['series-detail', id] as const,
  media: (id: string) => ['media', id] as const,
  recent: (limit: number) => ['recent', limit] as const,
  continue: (limit: number) => ['continue', limit] as const,
  review: ['review-metadata'] as const,
  pairingCode: ['pairing-code'] as const,
  mpv: ['mpv-diagnostics'] as const
}

export function useHealth() {
  return useQuery({
    queryKey: queryKeys.health,
    queryFn: async () => unwrap(await window.tvstream.api.checkConnection()),
    refetchInterval: 15000,
    retry: false,
    staleTime: 5000
  })
}

export function useSystemInfo(enabled = true) {
  return useQuery({
    queryKey: queryKeys.systemInfo,
    queryFn: async () => unwrap(await window.tvstream.api.systemInfo()),
    enabled,
    staleTime: 60000
  })
}

export function useMovies(query: LibraryQuery) {
  return useQuery({
    queryKey: queryKeys.movies(query),
    queryFn: async () => unwrap(await window.tvstream.api.listMovies(query)),
    placeholderData: (previous) => previous,
    staleTime: 20000
  })
}

export function useSeries(query: LibraryQuery) {
  return useQuery({
    queryKey: queryKeys.series(query),
    queryFn: async () => unwrap(await window.tvstream.api.listSeries(query)),
    placeholderData: (previous) => previous,
    staleTime: 20000
  })
}

export function useSeriesDetail(id: string) {
  return useQuery({
    queryKey: queryKeys.seriesDetail(id),
    queryFn: async () => unwrap(await window.tvstream.api.getSeries(id)),
    staleTime: 20000
  })
}

export function useMediaDetail(id: string) {
  return useQuery({
    queryKey: queryKeys.media(id),
    queryFn: async () => unwrap(await window.tvstream.api.getMedia(id)),
    staleTime: 15000
  })
}

export function useRecent(limit = 20) {
  return useQuery({
    queryKey: queryKeys.recent(limit),
    queryFn: async () => unwrap(await window.tvstream.api.recent(limit)),
    staleTime: 20000
  })
}

export function useContinueWatching(limit = 20) {
  return useQuery({
    queryKey: queryKeys.continue(limit),
    queryFn: async () => unwrap(await window.tvstream.api.continueWatching(limit)),
    staleTime: 15000
  })
}

export function useReviewMetadata(enabled = true) {
  return useQuery({
    queryKey: queryKeys.review,
    queryFn: async () => unwrap(await window.tvstream.api.reviewMetadata()),
    enabled,
    staleTime: 10000
  })
}

export function usePairingCode(enabled = true) {
  return useQuery({
    queryKey: queryKeys.pairingCode,
    queryFn: async () => unwrap(await window.tvstream.api.createPairingCode()),
    enabled,
    retry: false,
    staleTime: 0,
    gcTime: 0,
    refetchOnWindowFocus: false
  })
}

export function useMpvDiagnostics() {
  return useQuery({
    queryKey: queryKeys.mpv,
    queryFn: async () => unwrap(await window.tvstream.mpv.diagnose()),
    staleTime: 30000
  })
}
