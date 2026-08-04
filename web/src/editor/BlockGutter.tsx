import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Editor } from '@tiptap/react'
import { GripVertical } from 'lucide-react'

/**
 * The grip beside the block under the cursor. DragHandle is what knows which block that is and
 * where it sits, so the gutter rides on it rather than tracking hover itself.
 */
export function BlockGutter({ editor }: { editor: Editor }) {
  return (
    <DragHandle editor={editor} className="lm-gutter">
      {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
      <div className="flex items-center pr-2">
        <span
          aria-label="Drag block"
          className="grid size-6 cursor-grab place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2 active:cursor-grabbing"
        >
          <GripVertical className="size-4" aria-hidden />
        </span>
      </div>
    </DragHandle>
  )
}
