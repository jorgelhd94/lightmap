import { Search, X } from 'lucide-react'

import type { PlanStatus } from '@/api/types'
import { Input } from '@/components/ui/input'
import { STATUS_META, STATUS_ORDER } from '@/lib/status'
import { cn } from '@/lib/utils'

interface PlanFiltersProps {
  selected: PlanStatus[]
  counts: Partial<Record<PlanStatus, number>>
  onToggle: (status: PlanStatus) => void
  onClear: () => void
  query: string
  onQueryChange: (query: string) => void
}

export function PlanFilters({
  selected,
  counts,
  onToggle,
  onClear,
  query,
  onQueryChange,
}: PlanFiltersProps) {
  const visible = STATUS_ORDER.filter(
    (status) => (counts[status] ?? 0) > 0 || selected.includes(status),
  )

  return (
    <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
      <div className="flex flex-wrap items-center gap-1.5">
        {visible.map((status) => {
          const meta = STATUS_META[status]
          const active = selected.includes(status)
          return (
            <button
              key={status}
              type="button"
              onClick={() => onToggle(status)}
              aria-pressed={active}
              className={cn(
                'inline-flex h-7 items-center gap-1.5 rounded-md border px-2 text-xs font-medium transition-colors',
                'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                active
                  ? 'border-line-strong bg-raised text-ink'
                  : 'border-line bg-surface text-ink-3 hover:border-line-strong hover:text-ink-2',
              )}
            >
              <span className={cn('size-1.5 rounded-full', meta.dot)} aria-hidden />
              {meta.label}
              <span className="tabular text-ink-3">{counts[status] ?? 0}</span>
            </button>
          )
        })}

        {selected.length > 0 && (
          <button
            type="button"
            onClick={onClear}
            className="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs text-ink-3 transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <X className="size-3" aria-hidden />
            Clear
          </button>
        )}
      </div>

      <div className="relative lg:w-64">
        <Search
          className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-ink-3"
          aria-hidden
        />
        <Input
          type="search"
          value={query}
          onChange={(event) => onQueryChange(event.target.value)}
          placeholder="Filter by title"
          aria-label="Filter plans by title"
          className="h-8 bg-surface pl-8 text-sm"
        />
      </div>
    </div>
  )
}
