import { useEffect, useRef, useState } from 'react'

import { BlockChoiceList } from '@/editor/BlockChoiceList'
import type { BlockChoice } from '@/editor/BlockMenu'
import type { SlashHandlers, SlashState } from '@/editor/slashCommand'

const NAV_KEYS = ['ArrowDown', 'ArrowUp', 'Enter', 'Escape']

/**
 * The menu "/" opens. It follows the caret rather than a trigger element, so it is placed by
 * hand instead of by a popover — a caret is not a DOM node to anchor to.
 */
export function useSlashMenu(): { handlers: SlashHandlers; menu: React.ReactNode } {
  const [state, setState] = useState<SlashState | null>(null)
  const [active, setActive] = useState(0)
  // The key handler runs inside ProseMirror, which does not see React state updates in time.
  const latest = useRef<{ state: SlashState | null; active: number }>({ state: null, active: 0 })
  latest.current = { state, active }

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

  const menu = state ? (
    <div
      role="listbox"
      className="fixed z-50 w-60 rounded-md border border-line bg-overlay p-1 shadow-lg"
      style={{ left: state.at.left, top: state.at.bottom + 6 }}
    >
      <BlockChoiceList groups={state.groups} onChoose={choose} active={active} />
    </div>
  ) : null

  return { handlers, menu }
}

const flatten = (s: SlashState) => s.groups.flatMap((g) => g.choices)
const count = (s: SlashState) => flatten(s).length
