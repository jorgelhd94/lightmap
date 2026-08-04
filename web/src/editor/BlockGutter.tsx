import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Editor } from '@tiptap/react'
import type { Node } from '@tiptap/pm/model'
import { GripVertical } from 'lucide-react'
import { useRef, useState } from 'react'

import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { BlockActions } from '@/editor/BlockActions'

interface Target {
  pos: number
  node: Node
}

/**
 * The grip beside the block under the cursor: press and move to drag it, click to act on it.
 * DragHandle is what knows which block that is and where it sits, so the gutter rides on it
 * rather than tracking hover itself.
 */
export function BlockGutter({ editor }: { editor: Editor }) {
  const [open, setOpen] = useState(false)
  const target = useRef<Target | null>(null)

  // The plugin hides the grip the moment the pointer leaves the block, which would take the
  // menu's own anchor away with it. Locking freezes the grip where it is until the menu closes.
  // The lock travels as transaction meta rather than a command: those come from the extension,
  // and the React component builds its plugin without them.
  const show = (next: boolean) => {
    setOpen(next)
    editor.view.dispatch(
      editor.state.tr.setMeta('lockDragHandle', next).setMeta('addToHistory', false),
    )
  }

  const act = (run: (at: Target) => void) => () => {
    const at = target.current
    show(false)
    if (at) run(at)
  }

  const duplicate = act(({ pos, node }) => {
    const copy = node.toJSON()
    // A copy that kept the id would be the same block twice, which the domain refuses outright.
    editor
      .chain()
      .insertContentAt(pos + node.nodeSize, { ...copy, attrs: { ...copy.attrs, blockId: '' } })
      .run()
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

  return (
    <Popover open={open} onOpenChange={show}>
      <DragHandle
        editor={editor}
        className={open ? 'lm-gutter lm-gutter-open' : 'lm-gutter'}
        // Frozen while the menu is open: the pointer travels over other blocks on its way there,
        // and the action has to land on the block it was opened from.
        onNodeChange={({ node, pos }) => {
          if (!open) target.current = node ? { pos, node } : null
        }}
      >
        {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
        <div className="flex items-center pr-2">
          <PopoverAnchor asChild>
            <span
              aria-label="Block actions"
              onClick={() => show(!open)}
              className="grid size-6 cursor-grab place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2 active:cursor-grabbing"
            >
              <GripVertical className="size-4" aria-hidden />
            </span>
          </PopoverAnchor>
        </div>
      </DragHandle>

      <PopoverContent
        align="start"
        side="bottom"
        sideOffset={6}
        className="w-56 border-line bg-overlay p-1"
        onOpenAutoFocus={(event) => event.preventDefault()}
      >
        <BlockActions onDuplicate={duplicate} onDelete={remove} onInsertBelow={insertBelow} />
      </PopoverContent>
    </Popover>
  )
}
