import type { JSONContent } from '@tiptap/core'
import { Plus } from 'lucide-react'
import { useState } from 'react'

import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { BlockChoiceList } from '@/editor/BlockChoiceList'
import { BLOCK_GROUPS } from '@/editor/BlockMenu'

interface InsertBlockMenuProps {
  className: string
  onInsert: (node: JSONContent) => void
}

export function InsertBlockMenu({ className, onInsert }: InsertBlockMenuProps) {
  const [open, setOpen] = useState(false)

  const choose = (node: JSONContent) => {
    setOpen(false)
    onInsert(node)
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverAnchor asChild>
        {/* The gutter around this is draggable, so a hand that moves five pixels while pressing
            starts a drag and the click never arrives. Opening on pointerdown, with the default
            prevented so no drag begins, is what makes the button answer a real hand. */}
        <button
          type="button"
          className={className}
          aria-label="Insert a block below"
          draggable={false}
          onPointerDown={(event) => {
            event.preventDefault()
            setOpen((current) => !current)
          }}
        >
          <Plus className="size-4" aria-hidden />
        </button>
      </PopoverAnchor>

      <PopoverContent
        align="start"
        side="bottom"
        sideOffset={6}
        className="w-60 border-line bg-overlay p-1"
        // The editor keeps the caret; taking focus here would collapse the selection we insert at.
        onOpenAutoFocus={(event) => event.preventDefault()}
      >
        <BlockChoiceList groups={BLOCK_GROUPS} onChoose={(choice) => choose(choice.node)} />
      </PopoverContent>
    </Popover>
  )
}
