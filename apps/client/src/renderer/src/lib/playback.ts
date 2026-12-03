import { create } from 'zustand'
import type { PlayMediaInput, PlaybackState } from '@shared/contract'

interface PlaybackStore {
  state: PlaybackState
  error: string | null
  notice: string | null
  setState: (state: PlaybackState) => void
  setError: (message: string | null) => void
  setNotice: (message: string | null) => void
  play: (input: PlayMediaInput) => Promise<boolean>
}

const idle: PlaybackState = {
  status: 'idle',
  mode: null,
  positionMs: 0,
  durationMs: 0,
  volume: 100,
  muted: false
}

export const usePlayback = create<PlaybackStore>((set) => ({
  state: idle,
  error: null,
  notice: null,
  setState: (state) => set({ state }),
  setError: (error) => set({ error }),
  setNotice: (notice) => set({ notice }),
  play: async (input) => {
    set({ error: null, notice: null })
    const result = await window.tvstream.playback.play(input)
    if (!result.ok) {
      set({ error: result.error.message })
      return false
    }
    set({ state: result.data })
    return true
  }
}))

export function isPlaybackActive(state: PlaybackState): boolean {
  return state.status === 'loading' || state.status === 'playing' || state.status === 'paused'
}
