import { GripVertical, Plus } from 'lucide-react'
import { useState } from 'react'

import type { BlockType } from '@/api/types'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { BlockMenu } from '@/editor/menu/BlockMenu'
import { BlockPicker } from '@/editor/menu/BlockPicker'
import { usePlanDoc } from '@/editor/PlanDocContext'

/**
 * Notion's order: the plus is the outer control, the drag handle sits next to the text. Both live
 * outside the measure so appearing never shifts the line.
 */
interface NodeGutterProps {
  type?: BlockType
  onInsert: (type: BlockType) => void
  onTurnInto?: (type: BlockType) => void
  onDuplicate?: () => void
  onDelete?: () => void
}

export function NodeGutter({
  type,
  onInsert,
  onTurnInto,
  onDuplicate,
  onDelete,
}: NodeGutterProps) {
  const { editable } = usePlanDoc()
  const [open, setOpen] = useState(false)
  if (!editable) return null

  return (
    <div className="absolute -left-[6rem] top-0.5 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/node:opacity-100 focus-within:opacity-100">
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <button
            type="button"
            data-insert-block
            className="rounded p-1 text-ink-3 transition-colors hover:bg-raised hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Plus className="size-4" />
            <span className="sr-only">Insert a block below</span>
          </button>
        </PopoverTrigger>
        <PopoverContent align="start" side="bottom" className="w-auto border-line p-0">
          <BlockPicker
            onPick={(type) => {
              setOpen(false)
              onInsert(type)
            }}
          />
        </PopoverContent>
      </Popover>

      <span
        data-drag-handle
        draggable
        className="cursor-grab rounded p-1 text-ink-3 transition-colors hover:bg-raised hover:text-ink active:cursor-grabbing"
      >
        <GripVertical className="size-4" />
        <span className="sr-only">Drag to reorder</span>
      </span>

      {type && onTurnInto && onDuplicate && onDelete && (
        <BlockMenu
          type={type}
          onTurnInto={onTurnInto}
          onDuplicate={onDuplicate}
          onDelete={onDelete}
        />
      )}
    </div>
  )
}
