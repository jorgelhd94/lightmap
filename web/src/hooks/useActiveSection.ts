import { useEffect, useState } from 'react'

// Tracks which section is currently under the reader so the side nav can follow
// along. Observes the whole list at once instead of measuring on every scroll.
export function useActiveSection(ids: string[], root: HTMLElement | null): string | null {
  const [active, setActive] = useState<string | null>(ids[0] ?? null)
  const key = ids.join('|')

  useEffect(() => {
    const elements = key
      .split('|')
      .filter(Boolean)
      .map((id) => document.getElementById(id))
      .filter((element): element is HTMLElement => element !== null)

    if (elements.length === 0) return

    const visible = new Map<string, number>()
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            visible.set(entry.target.id, entry.boundingClientRect.top)
          } else {
            visible.delete(entry.target.id)
          }
        }
        const topmost = [...visible.entries()].sort((a, b) => a[1] - b[1])[0]
        if (topmost) setActive(topmost[0])
      },
      { root, rootMargin: '-80px 0px -55% 0px', threshold: 0 },
    )

    for (const element of elements) observer.observe(element)
    return () => observer.disconnect()
  }, [key, root])

  return active
}
