import { cn } from '@/lib/utils'

export interface TocEntry {
  id: string
  label: string
  /** Step ordinal; absent for the overview and the questions entry. */
  ordinal?: number
  badge?: number
  tone?: 'question' | 'brand'
}

interface PlanTOCProps {
  entries: TocEntry[]
  activeId: string | null
  onJump: (id: string) => void
}

// A spine rather than a list: the dots and the connecting line make it read as
// the order of the work, which is what the plan actually is.
export function PlanTOC({ entries, activeId, onJump }: PlanTOCProps) {
  const activeIndex = entries.findIndex((entry) => entry.id === activeId)

  return (
    <nav aria-label="On this plan">
      <p className="px-2 pb-3 text-2xs font-medium uppercase tracking-wider text-ink-3">
        On this plan
      </p>

      <ol className="relative">
        <span className="absolute bottom-3 left-[0.9375rem] top-3 w-px bg-line" aria-hidden />

        {entries.map((entry, index) => {
          const active = entry.id === activeId
          const passed = activeIndex >= 0 && index < activeIndex

          return (
            <li key={entry.id} className="relative">
              <button
                type="button"
                onClick={() => onJump(entry.id)}
                aria-current={active ? 'true' : undefined}
                className={cn(
                  'group flex w-full items-center gap-2.5 rounded-md py-1.5 pl-2 pr-2 text-left text-xs transition-colors',
                  'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                  active ? 'text-ink' : 'text-ink-3 hover:text-ink-2',
                )}
              >
                <span
                  className={cn(
                    'relative z-10 grid size-3 shrink-0 place-items-center rounded-full border transition-colors',
                    active
                      ? 'border-brand bg-brand'
                      : passed
                        ? 'border-line-strong bg-line-strong'
                        : 'border-line bg-canvas group-hover:border-line-strong',
                  )}
                  aria-hidden
                />

                {entry.ordinal !== undefined && (
                  <span className="tabular shrink-0 font-mono text-2xs text-ink-3">
                    {entry.ordinal}
                  </span>
                )}

                <span className={cn('min-w-0 flex-1 truncate', active && 'font-medium')}>
                  {entry.label}
                </span>

                {entry.badge !== undefined && entry.badge > 0 && (
                  <span
                    className={cn(
                      'tabular shrink-0 rounded px-1 text-2xs font-medium',
                      entry.tone === 'question'
                        ? 'bg-question-soft text-question'
                        : 'bg-brand-soft text-brand-hi',
                    )}
                  >
                    {entry.badge}
                  </span>
                )}
              </button>
            </li>
          )
        })}
      </ol>
    </nav>
  )
}
