import { useEffect, useLayoutEffect, useRef, useState } from 'react'

import { BlockChoiceList } from '@/editor/BlockChoiceList'
import type { BlockChoice } from '@/editor/BlockMenu'
import type { SlashHandlers, SlashState } from '@/editor/slashCommand'

const NAV_KEYS = ['ArrowDown', 'ArrowUp', 'Enter', 'Escape']

/** Tall enough for a group and a half, so what is off-screen is obviously scrollable. */
const MAX_HEIGHT = 320
const GAP = 6

/** Opens downwards unless the caret is low enough that the list would run off the screen. */
function place(at: { left: number; top: number; bottom: number }): React.CSSProperties {
  const below = window.innerHeight - at.bottom - GAP * 2
  const above = at.top - GAP * 2

  if (below < Math.min(MAX_HEIGHT, above)) {
    return { left: at.left, bottom: window.innerHeight - at.top + GAP, maxHeight: Math.min(MAX_HEIGHT, above) }
  }
  return { left: at.left, top: at.bottom + GAP, maxHeight: Math.min(MAX_HEIGHT, below) }
}

/** The menu "/" opens. A caret is not a DOM node, so it is placed from coordinates by hand. */
export function useSlashMenu(): { handlers: SlashHandlers; menu: React.ReactNode } {
  const [state, setState] = useState<SlashState | null>(null)
  const [active, setActive] = useState(0)
  // The key handler runs inside ProseMirror, which does not see React state updates in time.
  const latest = useRef<{ state: SlashState | null; active: number }>({ state: null, active: 0 })
  latest.current = { state, active }
  const list = useRef<HTMLDivElement | null>(null)

  const choose = (choice: BlockChoice) => {
    latest.current.state?.run(choice)
    setState(null)
  }

  const handlers: SlashHandlers = {
    // The suggestion plugin calls this from inside a ProseMirror dispatch. Setting React state
    // there lands in the middle of another component's render and is dropped, so it waits.
    onUpdate: (next) => {
      queueMicrotask(() => {
        setState(next)
        setActive((current) => Math.min(current, count(next) - 1))
      })
    },
    onClose: () => queueMicrotask(() => setState(null)),
    onKeyDown: (event) => {
      const { state: open, active: at } = latest.current
      if (!open || !NAV_KEYS.includes(event.key)) return false

      const total = count(open)
      if (event.key === 'Escape') {
        setState(null)
        return true
      }
      if (event.key === 'Enter') {
        const picked = flatten(open)[at]
        if (picked) choose(picked)
        return true
      }
      setActive((current) => (current + (event.key === 'ArrowDown' ? 1 : total - 1)) % total)
      return true
    },
  }

  useEffect(() => {
    if (state) setActive(0)
    // Only when the menu opens or closes, not on every keystroke inside it.
  }, [state === null])

  // The arrow keys move a highlight that can sit below the fold, and a highlight you cannot see
  // is a menu you cannot navigate. Layout effect, so it never paints at the wrong offset.
  useLayoutEffect(() => {
    list.current?.querySelector('[data-active]')?.scrollIntoView({ block: 'nearest' })
  }, [active, state])

  const menu = state ? (
    <div
      role="listbox"
      ref={list}
      className="fixed z-50 w-60 overflow-y-auto rounded-md border border-line bg-overlay p-1 shadow-lg"
      style={place(state.at)}
    >
      <BlockChoiceList groups={state.groups} onChoose={choose} active={active} />
    </div>
  ) : null

  return { handlers, menu }
}

const flatten = (s: SlashState) => s.groups.flatMap((g) => g.choices)
const count = (s: SlashState) => flatten(s).length
