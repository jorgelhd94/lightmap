import type { LucideIcon } from 'lucide-react'

import { cn } from '@/lib/utils'

interface ToolbarButtonProps {
  label: string
  onClick: () => void
  active?: boolean
  icon?: LucideIcon
  /** Used where an icon would be less legible than the name of the level, as in "H1". */
  text?: string
}

export function ToolbarButton({ label, onClick, active, icon: Icon, text }: ToolbarButtonProps) {
  return (
    <button
      type="button"
      aria-label={label}
      aria-pressed={active}
      // The editor keeps its selection: without this the press blurs it and there is nothing to mark.
      onMouseDown={(event) => event.preventDefault()}
      onClick={onClick}
      className={cn(
        'grid h-7 min-w-7 place-items-center rounded px-1.5 text-sm transition-colors',
        active ? 'bg-raised text-brand-hi' : 'text-ink-2 hover:bg-raised hover:text-ink',
      )}
    >
      {Icon ? <Icon className="size-4" aria-hidden /> : text}
    </button>
  )
}
