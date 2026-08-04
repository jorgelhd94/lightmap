import { DragHandle } from '@tiptap/extension-drag-handle-react'
import type { Editor } from '@tiptap/react'
import { GripVertical, Plus } from 'lucide-react'

import { cn } from '@/lib/utils'

const control =
  'grid size-6 place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2'

/**
 * The controls that appear beside the block under the cursor. DragHandle is what knows which
 * block that is and where it sits, so the gutter rides on it rather than tracking hover itself.
 */
export function BlockGutter({ editor }: { editor: Editor }) {
  return (
    <DragHandle editor={editor} className="lm-gutter">
      {/* The plugin puts this box's right edge on the text edge, so the gap has to live inside. */}
      <div className="flex items-center gap-0.5 pr-2">
        <button type="button" className={control} aria-label="Insert a block below">
          <Plus className="size-4" aria-hidden />
        </button>
        <span className={cn(control, 'cursor-grab active:cursor-grabbing')} aria-label="Drag block">
          <GripVertical className="size-4" aria-hidden />
        </span>
      </div>
    </DragHandle>
  )
}
