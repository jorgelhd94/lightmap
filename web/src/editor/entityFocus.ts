import { useSyncExternalStore } from 'react'

let focused: string | null = null
const listeners = new Set<() => void>()

/**
 * Which entity the pointer is pointing at, shared by every `data_model` block in the document.
 * One entity is one block, so hovering a foreign key has to reach a card the hovering component
 * does not render and cannot see — and node views live in portals, past any React context the
 * editor could hand down.
 */
export function focusEntity(name: string | null) {
  const next = name?.trim().toLowerCase() || null
  if (next === focused) return
  focused = next
  for (const listen of listeners) listen()
}

export function useFocusedEntity(): string | null {
  return useSyncExternalStore(
    (listen) => {
      listeners.add(listen)
      return () => listeners.delete(listen)
    },
    () => focused,
  )
}

/** A foreign key is written `users.id`, and the table it points at is everything before the dot. */
export const tableOf = (reference: string) => reference.split('.')[0]?.trim() ?? ''
