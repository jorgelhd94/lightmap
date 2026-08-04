import type { JSONContent } from '@tiptap/core'
import { Plus } from 'lucide-react'
import { useState } from 'react'

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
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
      <PopoverTrigger asChild>
        <button type="button" className={className} aria-label="Insert a block below">
          <Plus className="size-4" aria-hidden />
        </button>
      </PopoverTrigger>

      <PopoverContent
        align="start"
        side="bottom"
        sideOffset={6}
        className="w-60 border-line bg-overlay p-1"
        // The editor keeps the caret; taking focus here would collapse the selection we insert at.
        onOpenAutoFocus={(event) => event.preventDefault()}
      >
        {BLOCK_GROUPS.map((group) => (
          <div key={group.title}>
            <p className="px-2 pb-1 pt-1.5 text-2xs uppercase tracking-wider text-ink-3">
              {group.title}
            </p>
            {group.choices.map((choice) => (
              <button
                key={choice.label}
                type="button"
                onClick={() => choose(choice.node)}
                className="flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm text-ink-2 transition-colors hover:bg-raised hover:text-ink"
              >
                <choice.icon className="size-4 shrink-0 text-ink-3" aria-hidden />
                <span className="flex-1">{choice.label}</span>
                {choice.shortcut && (
                  <span className="font-mono text-2xs text-ink-3">{choice.shortcut}</span>
                )}
              </button>
            ))}
          </div>
        ))}
      </PopoverContent>
    </Popover>
  )
}
