import { create } from 'zustand'

export type Route =
  | { name: 'home' }
  | { name: 'movies' }
  | { name: 'series' }
  | { name: 'series-detail'; id: string }
  | { name: 'media'; id: string }
  | { name: 'settings' }
  | { name: 'review' }
  | { name: 'pair' }

interface NavigationState {
  route: Route
  stack: Route[]
  go: (route: Route, options?: { root?: boolean }) => void
  back: () => void
  reset: (route: Route) => void
}

export function routeKey(route: Route): string {
  if (route.name === 'media') return `${route.name}:${route.id}`
  if (route.name === 'series-detail') return `${route.name}:${route.id}`
  return route.name
}

export const useNavigation = create<NavigationState>((set) => ({
  route: { name: 'home' },
  stack: [],
  go: (route, options) =>
    set((current) => {
      if (routeKey(current.route) === routeKey(route)) return current
      if (options?.root) {
        return { route, stack: [] }
      }
      return { route, stack: [...current.stack, current.route] }
    }),
  back: () =>
    set((current) => {
      const previous = current.stack[current.stack.length - 1]
      if (!previous) {
        return { route: { name: 'home' }, stack: [] }
      }
      return { route: previous, stack: current.stack.slice(0, -1) }
    }),
  reset: (route) => set({ route, stack: [] })
}))

export function goRoot(route: Route): void {
  useNavigation.getState().go(route, { root: true })
}
