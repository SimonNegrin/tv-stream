import { useEffect } from 'react'
import type { NavigationAction } from '@tvstream/shared'
import { routeKey, useNavigation } from './navigation'
import { isPlaybackActive, usePlayback } from './playback'

type Direction = 'up' | 'down' | 'left' | 'right'

function focusableElements(): HTMLElement[] {
  return Array.from(document.querySelectorAll<HTMLElement>('[data-focusable]')).filter((element) => {
    if (element.hasAttribute('disabled') || element.getAttribute('aria-disabled') === 'true') return false
    const rect = element.getBoundingClientRect()
    return rect.width > 0 && rect.height > 0 && element.offsetParent !== null
  })
}

function isTextInput(element: Element | null): boolean {
  if (!element) return false
  if (element instanceof HTMLInputElement || element instanceof HTMLTextAreaElement) return true
  if (element instanceof HTMLSelectElement) return true
  return (element as HTMLElement).isContentEditable
}

export function focusFirst(): void {
  const preferred = document.querySelector<HTMLElement>('[data-autofocus]')
  const target = preferred && preferred.offsetParent !== null ? preferred : focusableElements()[0]
  target?.focus({ preventScroll: true })
}

export function moveFocus(direction: Direction): boolean {
  const elements = focusableElements()
  if (elements.length === 0) return false

  let current = document.activeElement instanceof HTMLElement ? document.activeElement : null
  if (!current || !elements.includes(current)) {
    focusFirst()
    return true
  }

  const currentRect = current.getBoundingClientRect()
  const cx = currentRect.left + currentRect.width / 2
  const cy = currentRect.top + currentRect.height / 2

  let best: HTMLElement | null = null
  let bestScore = Number.POSITIVE_INFINITY

  for (const element of elements) {
    if (element === current) continue
    const rect = element.getBoundingClientRect()
    const ex = rect.left + rect.width / 2
    const ey = rect.top + rect.height / 2
    const dx = ex - cx
    const dy = ey - cy

    let primary: number
    let secondary: number
    switch (direction) {
      case 'up':
        if (dy > -6) continue
        primary = -dy
        secondary = Math.abs(dx)
        break
      case 'down':
        if (dy < 6) continue
        primary = dy
        secondary = Math.abs(dx)
        break
      case 'left':
        if (dx > -6) continue
        primary = -dx
        secondary = Math.abs(dy)
        break
      case 'right':
        if (dx < 6) continue
        primary = dx
        secondary = Math.abs(dy)
        break
    }

    const score = primary + secondary * 2.4
    if (score < bestScore) {
      bestScore = score
      best = element
    }
  }

  if (!best) return false
  best.focus({ preventScroll: true })
  best.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' })
  return true
}

export function activateFocused(): boolean {
  const active = document.activeElement
  if (!(active instanceof HTMLElement)) return false
  if (!active.hasAttribute('data-focusable')) return false
  active.click()
  return true
}

export function applyNavigation(action: NavigationAction): void {
  const navigation = useNavigation.getState()
  switch (action) {
    case 'up':
    case 'down':
    case 'left':
    case 'right':
      moveFocus(action)
      return
    case 'select':
      activateFocused()
      return
    case 'back':
      navigation.back()
      return
    case 'home':
      navigation.reset({ name: 'home' })
      return
  }
}

export function useKeyboardNavigation(): void {
  const route = useNavigation((state) => state.route)

  useEffect(() => {
    const timer = setTimeout(focusFirst, 140)
    return () => clearTimeout(timer)
  }, [routeKey(route)])

  useEffect(() => {
    const observer = new MutationObserver(() => {
      const active = document.activeElement
      if (
        !active ||
        active === document.body ||
        active === document.documentElement ||
        !document.contains(active)
      ) {
        const preferred = document.querySelector<HTMLElement>('[data-autofocus]')
        if (preferred && preferred.offsetParent !== null) {
          preferred.focus({ preventScroll: true })
        }
      }
    })
    observer.observe(document.body, { childList: true, subtree: true })
    return () => observer.disconnect()
  }, [])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent): void {
      if (isPlaybackActive(usePlayback.getState().state)) return
      const target = event.target instanceof Element ? event.target : null
      if (isTextInput(target)) {
        if (event.key === 'Escape' && target instanceof HTMLElement) target.blur()
        return
      }

      const navigation = useNavigation.getState()

      switch (event.key) {
        case 'ArrowUp':
          event.preventDefault()
          moveFocus('up')
          return
        case 'ArrowDown':
          event.preventDefault()
          moveFocus('down')
          return
        case 'ArrowLeft':
          event.preventDefault()
          moveFocus('left')
          return
        case 'ArrowRight':
          event.preventDefault()
          moveFocus('right')
          return
        case 'Escape':
        case 'Backspace':
          event.preventDefault()
          navigation.back()
          return
        case 'Home':
          event.preventDefault()
          navigation.reset({ name: 'home' })
          return
        default:
          return
      }
    }

    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])
}
