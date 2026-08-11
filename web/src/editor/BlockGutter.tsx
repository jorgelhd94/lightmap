import type { JSONContent } from '@tiptap/core'
import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Node } from '@tiptap/pm/model'
import type { Editor } from '@tiptap/react'
import { GripVertical } from 'lucide-react'
import { useCallback, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { BlockActions } from '@/editor/BlockActions'

interface Target {
  pos: number
  node: Node
}

/**
 * A copy that kept its ids would be the same blocks twice, which the domain refuses outright.
 * It recurses because a list item duplicates the sublist hanging off it, ids and all.
 */
function freshIds(node: JSONContent): JSONContent {
  const copy: JSONContent = { ...node }
  if (copy.attrs && 'blockId' in copy.attrs) copy.attrs = { ...copy.attrs, blockId: '' }
  if (copy.content) copy.content = copy.content.map(freshIds)
  return copy
}

interface Opened extends Target {
  /** Where the grip was when it was clicked, measured against the document rather than the screen. */
  left: number
  top: number
}

const GRIP =
  'grid size-6 cursor-grab place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2 active:cursor-grabbing'

/**
 * The grip beside the block under the cursor: press and move to drag it, click to act on it.
 * DragHandle is what knows which block that is and where it sits, so the gutter rides on it
 * rather than tracking hover itself.
 */
export function BlockGutter({ editor }: { editor: Editor }) {
  // The live grip keeps following the pointer, so every other block still answers a hover. The
  // open menu gets a still copy of it, left where it was clicked, to belong to and hang off.
  const [opened, setOpened] = useState<Opened | null>(null)
  const hovered = useRef<Target | null>(null)
  const openedAt = useRef<Opened | null>(null)

  const close = () => {
    openedAt.current = null
    setOpened(null)
  }

  // The box the live handle is appended to, and the one the still copy has to share, or the copy
  // holds still while the document scrolls. Read at every use and never captured: EditorContent
  // moves the editor's DOM into place after this component first renders, so a parent held from
  // that render is a detached node that measures zero.
  const frame = () => editor.view.dom.parentElement

  const openOn = (grip: HTMLElement) => {
    const at = hovered.current
    const host = frame()
    if (!at || !host) return
    const rect = grip.getBoundingClientRect()
    const base = host.getBoundingClientRect()
    const next = { ...at, left: rect.left - base.left, top: rect.top - base.top }
    openedAt.current = next
    setOpened(next)
  }

  // Stable, or DragHandle rebuilds its plugin on every render of this component.
  const onNodeChange = useCallback(({ node, pos }: { node: Node | null; pos: number }) => {
    hovered.current = node ? { pos, node } : null
  }, [])

  // A second click on the same block closes; a click on another block moves the menu there.
  const onGripClick = (event: React.MouseEvent<HTMLElement>) => {
    if (openedAt.current && openedAt.current.pos === hovered.current?.pos) close()
    else openOn(event.currentTarget)
  }

  const act = (run: (at: Target) => void) => () => {
    const at = openedAt.current
    close()
    if (at) run(at)
  }

  const duplicate = act(({ pos, node }) => {
    editor.chain().insertContentAt(pos + node.nodeSize, freshIds(node.toJSON())).run()
  })

  const remove = act(({ pos, node }) => {
    editor.chain().deleteRange({ from: pos, to: pos + node.nodeSize }).run()
  })

  const insertBelow = act(({ pos, node }) => {
    editor
      .chain()
      .insertContentAt(pos + node.nodeSize, { type: 'paragraph' })
      .focus()
      .run()
  })

  const host = frame()

  return (
    <Popover open={opened !== null} onOpenChange={(next) => !next && close()}>
      {/* Not `nested`: reaching inside a list costs the grip everywhere else — it stops appearing
          on paragraphs and headings, and lands on the text of the item it points at. The gutter
          belongs to the top-level block, so a list answers as one. */}
      <DragHandle editor={editor} className="lm-gutter" onNodeChange={onNodeChange}>
        {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
        <div className="flex items-center pr-2">
          <span aria-label="Block actions" className={GRIP} onClick={onGripClick}>
            <GripVertical className="size-4" aria-hidden />
          </span>
        </div>
      </DragHandle>

      {opened &&
        host &&
        createPortal(
          <PopoverAnchor asChild>
            <span
              aria-hidden
              className={`${GRIP} absolute z-40 bg-raised text-ink-2`}
              style={{ left: opened.left, top: opened.top }}
            >
              <GripVertical className="size-4" />
            </span>
          </PopoverAnchor>,
          host,
        )}

      <PopoverContent
        align="start"
        side="bottom"
        sideOffset={6}
        className="w-56 border-line bg-overlay p-1"
        onOpenAutoFocus={(event) => event.preventDefault()}
        // A click on any grip is the grip's to decide, not a dismissal: otherwise reopening the
        // menu on another block takes two clicks, the first of which only closes this one.
        onInteractOutside={(event) => {
          if ((event.target as HTMLElement | null)?.closest('[aria-label="Block actions"]')) {
            event.preventDefault()
          }
        }}
      >
        <BlockActions onDuplicate={duplicate} onDelete={remove} onInsertBelow={insertBelow} />
      </PopoverContent>
    </Popover>
  )
}
