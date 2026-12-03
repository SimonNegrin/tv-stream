import { createContext, useContext, type ReactNode } from 'react'
import type { ClientConfig } from '@shared/contract'

interface AppConfigValue {
  config: ClientConfig
  setConfig: (config: ClientConfig) => void
}

const AppConfigContext = createContext<AppConfigValue | null>(null)

export function AppConfigProvider({
  config,
  setConfig,
  children
}: {
  config: ClientConfig
  setConfig: (config: ClientConfig) => void
  children: ReactNode
}) {
  return <AppConfigContext.Provider value={{ config, setConfig }}>{children}</AppConfigContext.Provider>
}

export function useAppConfig(): AppConfigValue {
  const value = useContext(AppConfigContext)
  if (!value) throw new Error('useAppConfig debe usarse dentro de AppConfigProvider')
  return value
}

export function useServerAsset(path?: string): string | undefined {
  const { config } = useAppConfig()
  if (!path) return undefined
  if (/^https?:\/\//i.test(path)) return path
  try {
    return new URL(path, `${config.serverUrl}/`).toString()
  } catch {
    return undefined
  }
}
