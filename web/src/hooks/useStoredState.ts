import { useCallback, useEffect, useState } from 'react'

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
    window.addEventListener('lightmap:preference', onChange)
    return () => window.removeEventListener('lightmap:preference', onChange)
  }, [key, isValid])

  const update = useCallback(
    (next: T) => {
      window.localStorage.setItem(key, next)
      window.dispatchEvent(
        new CustomEvent('lightmap:preference', { detail: { key, value: next } }),
      )
    },
    [key],
  )

  return [value, update]
}
