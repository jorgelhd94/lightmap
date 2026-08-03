import { useCallback, useEffect, useState } from 'react'

/**
 * A preference that outlives the page, shared by every component using the same
 * key — a diagram style toggled on one block applies to the whole document.
 */
export function useStoredState<T extends string>(
  key: string,
  fallback: T,
  isValid: (value: string) => value is T,
): [T, (next: T) => void] {
  const [value, setValue] = useState<T>(() => {
    const stored = window.localStorage.getItem(key)
    return stored && isValid(stored) ? stored : fallback
  })

  useEffect(() => {
    const onChange = (event: Event) => {
      const detail = (event as CustomEvent<{ key: string; value: string }>).detail
      if (detail.key === key && isValid(detail.value)) setValue(detail.value)
    }
    window.addEventListener('lighten:preference', onChange)
    return () => window.removeEventListener('lighten:preference', onChange)
  }, [key, isValid])

  const update = useCallback(
    (next: T) => {
      window.localStorage.setItem(key, next)
      window.dispatchEvent(
        new CustomEvent('lighten:preference', { detail: { key, value: next } }),
      )
    },
    [key],
  )

  return [value, update]
}
