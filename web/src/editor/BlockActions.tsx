import { Copy, Plus, Trash2, type LucideIcon } from 'lucide-react'

import { cn } from '@/lib/utils'

export interface BlockActionsProps {
  onDuplicate: () => void
  onDelete: () => void
  onInsertBelow: () => void
}

interface Action {
  label: string
  icon: LucideIcon
  run: () => void
  destructive?: boolean
}

/** What can be done to the block the gutter is pointing at. */
export function BlockActions({ onDuplicate, onDelete, onInsertBelow }: BlockActionsProps) {
  const actions: Action[] = [
    { label: 'Duplicate', icon: Copy, run: onDuplicate },
    { label: 'Delete', icon: Trash2, run: onDelete, destructive: true },
    { label: 'Insert block below', icon: Plus, run: onInsertBelow },
  ]

  return (
    <>
      {actions.map((action) => (
        <button
          key={action.label}
          type="button"
          onMouseDown={(event) => event.preventDefault()}
          onClick={action.run}
          className={cn(
            'flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm transition-colors',
            action.destructive
              ? 'text-danger hover:bg-danger-soft'
              : 'text-ink-2 hover:bg-raised hover:text-ink',
          )}
        >
          <action.icon
            className={cn('size-4 shrink-0', action.destructive ? 'text-danger' : 'text-ink-3')}
            aria-hidden
          />
          {action.label}
        </button>
      ))}
    </>
  )
}
