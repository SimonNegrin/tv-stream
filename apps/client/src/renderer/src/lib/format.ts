export function formatDuration(ms?: number): string {
  if (!ms || ms <= 0) return '—'
  const totalSeconds = Math.floor(ms / 1000)
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  if (hours > 0) {
    return `${hours}:${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
  }
  return `${minutes}:${String(seconds).padStart(2, '0')}`
}

export function formatRemaining(positionMs: number, durationMs: number): string {
  const remaining = Math.max(0, durationMs - positionMs)
  return `${formatDuration(remaining)} restantes`
}

export function progressPercent(positionMs?: number, durationMs?: number): number {
  if (!positionMs || !durationMs || durationMs <= 0) return 0
  return Math.min(100, Math.max(0, (positionMs / durationMs) * 100))
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return '—'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = bytes
  let index = 0
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index++
  }
  return `${value.toFixed(index >= 2 ? 1 : 0)} ${units[index]}`
}

export function formatClock(date: Date): string {
  return new Intl.DateTimeFormat('es-ES', {
    hour: '2-digit',
    minute: '2-digit'
  }).format(date)
}

export function formatLongDate(date: Date): string {
  return new Intl.DateTimeFormat('es-ES', {
    weekday: 'long',
    day: 'numeric',
    month: 'long'
  }).format(date)
}

export function initials(title: string): string {
  return title
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

export function episodeCode(season?: number, episode?: number): string {
  const parts: string[] = []
  if (season !== undefined) parts.push(`T${String(season).padStart(2, '0')}`)
  if (episode !== undefined) parts.push(`E${String(episode).padStart(2, '0')}`)
  return parts.join('')
}

export function languageName(code?: string): string {
  if (!code) return 'Sin idioma'
  const normalized = code.toLowerCase()
  const names: Record<string, string> = {
    spa: 'Español',
    es: 'Español',
    eng: 'Inglés',
    en: 'Inglés',
    fre: 'Francés',
    fra: 'Francés',
    fr: 'Francés',
    ger: 'Alemán',
    deu: 'Alemán',
    de: 'Alemán',
    ita: 'Italiano',
    it: 'Italiano',
    por: 'Portugués',
    pt: 'Portugués',
    jpn: 'Japonés',
    ja: 'Japonés',
    und: 'Desconocido'
  }
  return names[normalized] ?? code.toUpperCase()
}
