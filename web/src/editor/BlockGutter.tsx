import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Node } from '@tiptap/pm/model'
import type { Editor } from '@tiptap/react'
import { GripVertical } from 'lucide-react'
import { useCallback, useRef, useState } from 'react'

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
  // Read inside the plugin callback, which must not be rebuilt when the menu opens.
  const isOpen = useRef(false)

  const show = (next: boolean) => {
    isOpen.current = next
    setOpen(next)
    // The plugin keeps its locked flag in a closure, and the lock arrives as transaction meta:
    // editor.commands.lockDragHandle belongs to the extension, and this component builds its
    // plugin without those commands.
    editor.view.dispatch(
      editor.state.tr.setMeta('lockDragHandle', next).setMeta('addToHistory', false),
    )
  }

  // Stable, so DragHandle never rebuilds the plugin and drops the lock with it.
  const onNodeChange = useCallback(({ node, pos }: { node: Node | null; pos: number }) => {
    if (!isOpen.current) target.current = node ? { pos, node } : null
  }, [])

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
      <DragHandle editor={editor} className="lm-gutter" onNodeChange={onNodeChange}>
        {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
        <div className="flex items-center pr-2">
          <PopoverAnchor asChild>
            <span
              aria-label="Block actions"
              data-menu-open={open || undefined}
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
