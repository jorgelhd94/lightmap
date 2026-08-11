import { useEditorState, type Editor } from '@tiptap/react'
import { History, ImageDown, MessageSquare, MessageSquarePlus } from 'lucide-react'
import { Fragment, useEffect, useRef, useState, type ReactNode, type RefObject } from 'react'

import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { isListContainer } from '@/editor/lists'
import { cn } from '@/lib/utils'

const ITEMS = new Set(['listItem', 'taskItem'])

interface Anchor {
  blockId: string
  top: number
  height: number
  /** True for the structured cards — the ones worth carrying out of the document as an image. */
  exportable: boolean
}

interface CommentRailProps {
  editor: Editor
  /** Open comments per block, so a block that carries feedback stays marked. */
  counts: Record<string, number>
  /** Blocks whose open feedback went stale under an edit — the loudest signal in the loop. */
  outdated: Set<string>
  /** The block whose thread is showing, kept lit while it is. */
  active: string | null
  /** False while the panel holds the thread, so it is never drawn in both places at once. */
  floating: boolean
  onPick: (blockId: string) => void
  /** Opens the export dialog for a structured block; prose never shows the button. */
  onExport: (blockId: string) => void
  /** The thread itself, drawn beside the block it belongs to. */
  children?: ReactNode
}

/**
 * One tab per block in the margin to the right of the document. A block carrying comments keeps
 * its tab; the rest show one while the pointer is on them, so the affordance is where the eye
 * already is without lighting up the whole page.
 */
export function CommentRail({
  editor,
  counts,
  outdated,
  active,
  floating,
  onPick,
  onExport,
  children,
}: CommentRailProps) {
  // Blocks come and go as the reviewer edits, and each arrival moves every tab below it.
  const ids = useEditorState({
    editor,
    selector: ({ editor: current }) => anchoredBlocks(current).map(([id]) => id).join(' '),
  })

  // Its own box rather than a portal into the editor: portalling into DOM ProseMirror manages
  // makes React tear down nodes their owner has already removed, which kills the whole tree on
  // the way out of the page. This overlays the same rect without sharing a parent with it.
  const box = useRef<HTMLDivElement>(null)
  const anchors = useAnchors(editor, box, ids)
  const hovered = useHoveredBlock(box, anchors)

  return (
    <Popover open={floating && active !== null} onOpenChange={(next) => !next && onPick('')}>
      <div ref={box} aria-hidden={false} className="pointer-events-none absolute inset-0">
      {anchors.map(({ blockId, top, exportable }) => {
        const count = counts[blockId] ?? 0
        const open = active === blockId
        const stale = outdated.has(blockId)
        const Icon = stale ? History : count > 0 ? MessageSquare : MessageSquarePlus

        const tab = (
          <button
            type="button"
            onClick={() => onPick(blockId)}
            aria-label={
              stale
                ? `${count} open comments, and this block changed after they were written`
                : count > 0
                  ? `${count} open comments on this block`
                  : 'Comment on this block'
            }
            style={{ top }}
            className={cn(
              'pointer-events-auto absolute left-full ml-2 flex h-6 items-center gap-1 rounded-md px-1.5 text-2xs transition-opacity',
              count > 0 || open || hovered === blockId ? 'opacity-100' : 'opacity-0',
              open
                ? 'bg-question-soft text-question'
                : stale
                  ? 'bg-flow-soft text-flow'
                  : count > 0
                    ? 'bg-raised text-ink-2 hover:text-ink'
                    : 'text-ink-3 hover:bg-raised hover:text-ink-2',
            )}
          >
            <Icon className="size-3.5" aria-hidden />
            {count > 0 && count}
          </button>
        )

        // Only the open one anchors the card; the rest are plain buttons in the margin.
        return (
          <Fragment key={blockId}>
            {open && floating ? <PopoverAnchor asChild>{tab}</PopoverAnchor> : tab}
            {exportable && (
              <button
                type="button"
                onClick={() => onExport(blockId)}
                aria-label="Export this block as an image"
                style={{ top: top + 28 }}
                className={cn(
                  'pointer-events-auto absolute left-full ml-2 flex h-6 items-center rounded-md px-1.5 text-ink-3 transition-opacity hover:bg-raised hover:text-ink-2',
                  hovered === blockId ? 'opacity-100' : 'opacity-0',
                )}
              >
                <ImageDown className="size-3.5" aria-hidden />
              </button>
            )}
          </Fragment>
        )
      })}
      </div>

      <PopoverContent
        side="right"
        align="start"
        sideOffset={8}
        collisionPadding={16}
        className="w-auto border-line bg-overlay p-3"
      >
        {children}
      </PopoverContent>
    </Popover>
  )
}

/**
 * Every block that can take a comment, with the position its DOM node is at. A list carries no id
 * of its own and each id inside it belongs to one item, so the walk has to reach in — that is the
 * whole reason one item is one block, and a tab on the list instead would anchor every bullet's
 * feedback to the same place.
 */
function anchoredBlocks(editor: Editor): [string, number, boolean][] {
  const out: [string, number, boolean][] = []

  editor.state.doc.descendants((node, pos, parent) => {
    const name = node.type.name
    if (isListContainer(name)) return true
    if (ITEMS.has(name)) {
      const id = String(node.attrs?.blockId ?? '')
      if (id) out.push([id, pos, false])
      return true
    }
    if (parent !== editor.state.doc) return false

    // A block minted this session has no id until the save returns, and a comment needs one.
    const id = String(node.attrs?.blockId ?? '')
    if (id) out.push([id, pos, name === 'planBlock'])
    return false
  })

  return out
}

/**
 * Where each block sits inside the editor's box. Re-measured when the document changes shape or
 * the column resizes; scrolling moves the box and the tabs with it, so it is not a trigger.
 */
function useAnchors(editor: Editor, box: RefObject<HTMLDivElement | null>, ids: string): Anchor[] {
  const [anchors, setAnchors] = useState<Anchor[]>([])

  useEffect(() => {
    const host = box.current
    if (!host) return

    const measure = () => {
      const base = host.getBoundingClientRect()
      const next: Anchor[] = []
      for (const [id, pos, exportable] of anchoredBlocks(editor)) {
        const dom = editor.view.nodeDOM(pos)
        if (dom instanceof HTMLElement) {
          const rect = dom.getBoundingClientRect()
          next.push({ blockId: id, top: rect.top - base.top, height: rect.height, exportable })
        }
      }
      setAnchors(next)
    }

    measure()
    // Blocks render their own content — a diagram, a highlighted fence — after the doc settles.
    const observer = new ResizeObserver(measure)
    observer.observe(host)
    return () => observer.disconnect()
  }, [editor, box, ids])

  return anchors
}

/**
 * The block under the pointer, decided by the rows already measured rather than by asking
 * ProseMirror. `posAtCoords` answers with a position, and an atom — every block with a node view,
 * which is most of them — has no position inside it to resolve, so it left them all unreachable.
 */
function useHoveredBlock(box: RefObject<HTMLDivElement | null>, anchors: Anchor[]): string | null {
  const [hovered, setHovered] = useState<string | null>(null)

  useEffect(() => {
    // The overlay takes no pointer events, so hover is watched on the box the document sits in.
    const host = box.current?.parentElement
    if (!host) return

    const onMove = (event: MouseEvent) => {
      // Read at every event: the box moves as the document scrolls under it.
      const base = box.current?.getBoundingClientRect()
      if (!base) return
      const y = event.clientY - base.top
      const at = anchors.find((row) => y >= row.top && y < row.top + row.height)
      setHovered(at?.blockId ?? null)
    }

    const onLeave = () => setHovered(null)
    host.addEventListener('mousemove', onMove)
    host.addEventListener('mouseleave', onLeave)
    return () => {
      host.removeEventListener('mousemove', onMove)
      host.removeEventListener('mouseleave', onLeave)
    }
  }, [box, anchors])

  return hovered
}
