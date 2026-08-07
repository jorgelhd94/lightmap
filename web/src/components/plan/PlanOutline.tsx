import { useEditorState, type Editor } from '@tiptap/react'
import { useEffect, useState } from 'react'

import { cn } from '@/lib/utils'

interface Entry {
  pos: number
  level: number
  text: string
}

/** Where a heading counts as reached: just under the top of the reading column. */
const CROSSING = 140

/**
 * The plan's parts, read off the headings the agent wrote — the same rule `Plan.Outline()` uses
 * on the server. Taken from the open document rather than the saved plan, so retyping a heading
 * moves the entry with the keystroke instead of after the next save.
 */
export function PlanOutline({ editor }: { editor: Editor }) {
  const entries = useEditorState({
    editor,
    selector: ({ editor: current }) => {
      const out: Entry[] = []
      current.state.doc.forEach((node, pos) => {
        const text = node.textContent.trim()
        if (node.type.name === 'heading' && text) {
          out.push({ pos, level: Number(node.attrs.level) || 2, text })
        }
      })
      return out
    },
  })

  const active = useActiveHeading(editor, entries)

  // A plan with no headings gets no column at all, rather than an empty one pushing the document.
  if (entries.length === 0) return null

  return (
    // Starts below the title and never rides higher than the top row, which the review controls own.
    <aside
      aria-label="On this plan"
      className="sticky top-0 mt-10 hidden h-fit max-h-[calc(100svh-3.5rem)] w-56 shrink-0 flex-col gap-1 overflow-y-auto pb-10 xl:flex"
    >
      <p className="px-2 pb-1 text-2xs uppercase tracking-wider text-ink-3">On this plan</p>

      {entries.map((entry) => (
        <button
          key={entry.pos}
          type="button"
          aria-current={entry.pos === active ? 'true' : undefined}
          onClick={() => jumpTo(editor, entry.pos)}
          className={cn(
            'group flex gap-2 rounded py-1 pr-2 text-left text-xs leading-snug transition-colors',
            entry.pos === active ? 'text-ink' : 'text-ink-3 hover:text-ink-2',
          )}
          style={{ paddingLeft: `${(entry.level - 2) * 0.75 + 0.5}rem` }}
        >
          {/* A rail rather than a dot: it marks where you are without adding a bullet column. */}
          <span
            aria-hidden
            className={cn(
              'w-0.5 shrink-0 self-stretch rounded-full transition-colors',
              entry.pos === active ? 'bg-brand' : 'bg-transparent group-hover:bg-line-strong',
            )}
          />
          {/* Two lines: headings run to 80 characters and one line would cut most of them off. */}
          <span className="line-clamp-2 min-w-0 flex-1">{entry.text}</span>
        </button>
      ))}
    </aside>
  )
}

function jumpTo(editor: Editor, pos: number) {
  const node = editor.view.nodeDOM(pos)
  if (node instanceof HTMLElement) node.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function scrollerOf(from: HTMLElement): HTMLElement | null {
  for (let node = from.parentElement; node; node = node.parentElement) {
    const overflow = getComputedStyle(node).overflowY
    if ((overflow === 'auto' || overflow === 'scroll') && node.scrollHeight > node.clientHeight) return node
  }
  return null
}

function atBottom(scroller: HTMLElement | null): boolean {
  if (!scroller) return false
  return scroller.scrollTop + scroller.clientHeight >= scroller.scrollHeight - 2
}

/**
 * The last heading to have crossed the top of the column. Listens in the capture phase because
 * the document scrolls inside a div, not the window, and the event is the only thing that names it.
 */
function useActiveHeading(editor: Editor, entries: Entry[]): number | null {
  const [active, setActive] = useState<number | null>(null)

  useEffect(() => {
    let queued = false

    const measure = () => {
      queued = false
      const last = entries[entries.length - 1]
      // The final sections never reach the top, so at the bottom the last heading is where you are.
      if (last && atBottom(scrollerOf(editor.view.dom))) {
        setActive(last.pos)
        return
      }
      let reached: number | null = entries[0]?.pos ?? null
      for (const entry of entries) {
        const node = editor.view.nodeDOM(entry.pos)
        if (node instanceof HTMLElement && node.getBoundingClientRect().top <= CROSSING) {
          reached = entry.pos
        }
      }
      setActive(reached)
    }

    const onScroll = () => {
      if (queued) return
      queued = true
      requestAnimationFrame(measure)
    }

    measure()
    document.addEventListener('scroll', onScroll, true)
    window.addEventListener('resize', onScroll)
    return () => {
      document.removeEventListener('scroll', onScroll, true)
      window.removeEventListener('resize', onScroll)
    }
  }, [editor, entries])

  return active
}
