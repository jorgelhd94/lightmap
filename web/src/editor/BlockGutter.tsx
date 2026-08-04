import type { JSONContent } from '@tiptap/core'
import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Editor } from '@tiptap/react'
import { GripVertical } from 'lucide-react'
import { useRef } from 'react'

import { InsertBlockMenu } from '@/editor/InsertBlockMenu'
import { cn } from '@/lib/utils'

const control =
  'grid size-6 place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2'

/**
 * The controls that appear beside the block under the cursor. DragHandle is what knows which
 * block that is and where it sits, so the gutter rides on it rather than tracking hover itself.
 */
export function BlockGutter({ editor }: { editor: Editor }) {
  // Where the gutter is pointing, so a block goes in below that one and not wherever the caret is.
  const anchor = useRef<{ pos: number; size: number } | null>(null)

  const insert = (node: JSONContent) => {
    const at = anchor.current
    if (!at) return
    editor.chain().insertContentAt(at.pos + at.size, node).focus().run()
  }

  return (
    <DragHandle
      editor={editor}
      className="lm-gutter"
      onNodeChange={({ node, pos }) => {
        anchor.current = node ? { pos, size: node.nodeSize } : null
      }}
    >
      {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
      <div className="flex items-center gap-0.5 pr-2">
        <InsertBlockMenu className={control} onInsert={insert} />
        <span className={cn(control, 'cursor-grab active:cursor-grabbing')} aria-label="Drag block">
          <GripVertical className="size-4" aria-hidden />
        </span>
      </div>
    </DragHandle>
  )
}
