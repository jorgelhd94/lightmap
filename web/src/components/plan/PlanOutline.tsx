import { cn } from '@/lib/utils'

export interface OutlineEntry {
  id: string
  label: string
  ordinal: number
}

interface PlanOutlineProps {
  entries: OutlineEntry[]
  activeId: string | null
  onJump: (id: string) => void
}

/** Links, not a panel: the outline is chrome and must not read as part of the document. */
export function PlanOutline({ entries, activeId, onJump }: PlanOutlineProps) {
  if (entries.length === 0) return null

  return (
    <nav aria-label="Steps" className="flex flex-col gap-1.5">
      {entries.map((entry) => (
        <button
          key={entry.id}
          type="button"
          onClick={() => onJump(entry.id)}
          className={cn(
            'truncate text-left text-2xs transition-colors hover:text-ink',
            activeId === entry.id ? 'text-ink' : 'text-ink-3',
          )}
        >
          <span className="tabular mr-1.5">{entry.ordinal}</span>
          {entry.label}
        </button>
      ))}
    </nav>
  )
}
