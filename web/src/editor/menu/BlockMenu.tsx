import { Copy, MoreVertical, Trash2 } from 'lucide-react'
import { useState } from 'react'

import type { BlockType } from '@/api/types'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { BLOCK_META } from '@/lib/blockMeta'

/**
 * Turn into only offers prose→prose. Turning a code block into an endpoint has no meaningful
 * payload mapping, so the menu does not pretend it does.
 */
const PROSE: BlockType[] = ['note', 'heading', 'callout', 'risk']

interface BlockMenuProps {
  type: BlockType
  onTurnInto: (type: BlockType) => void
  onDuplicate: () => void
  onDelete: () => void
}

export function BlockMenu({ type, onTurnInto, onDuplicate, onDelete }: BlockMenuProps) {
  const [open, setOpen] = useState(false)
  const canTurn = PROSE.includes(type)

  return (
    <DropdownMenu open={open} onOpenChange={setOpen}>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          className="rounded p-1 text-ink-3 transition-colors hover:bg-raised hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <MoreVertical className="size-4" />
          <span className="sr-only">Block actions</span>
        </button>
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start" className="w-44">
        {canTurn && (
          <>
            <DropdownMenuSub>
              <DropdownMenuSubTrigger>Turn into</DropdownMenuSubTrigger>
              <DropdownMenuSubContent>
                {PROSE.filter((candidate) => candidate !== type).map((candidate) => {
                  const meta = BLOCK_META[candidate]
                  return (
                    <DropdownMenuItem key={candidate} onSelect={() => onTurnInto(candidate)}>
                      <meta.icon className="size-3.5 text-ink-3" />
                      {meta.label}
                    </DropdownMenuItem>
                  )
                })}
              </DropdownMenuSubContent>
            </DropdownMenuSub>
            <DropdownMenuSeparator />
          </>
        )}

        <DropdownMenuItem onSelect={onDuplicate}>
          <Copy className="size-3.5 text-ink-3" />
          Duplicate
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={onDelete} className="text-danger focus:text-danger">
          <Trash2 className="size-3.5" />
          Delete
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
