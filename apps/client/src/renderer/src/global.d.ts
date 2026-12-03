import type { TvStreamBridge } from '@shared/contract'

declare global {
  interface Window {
    tvstream: TvStreamBridge
  }
}

export {}
