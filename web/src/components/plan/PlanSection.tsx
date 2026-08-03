import { ChevronDown } from 'lucide-react'
import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

interface PlanSectionProps {
  id: string
  title: ReactNode
  lead?: ReactNode
  meta?: ReactNode
  collapsed?: boolean
  onToggle?: () => void
  children: ReactNode
}

export function PlanSection({
  id,
  title,
  lead,
  meta,
  collapsed = false,
  onToggle,
  children,
}: PlanSectionProps) {
  const heading = (
    <div className="flex min-w-0 flex-1 items-center gap-2.5">
      {lead}
      <h2 className="min-w-0 truncate text-sm font-semibold tracking-tight text-ink">{title}</h2>
    </div>
  )

  return (
    <section
      id={id}
      className="scroll-mt-4 overflow-hidden rounded-xl border border-line bg-surface"
    >
      <header className="flex items-center gap-2 border-b border-line bg-raised/40 px-4 py-2.5">
        {onToggle ? (
          <button
            type="button"
            onClick={onToggle}
            aria-expanded={!collapsed}
            className="flex min-w-0 flex-1 items-center gap-2.5 rounded-md text-left transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <ChevronDown
              className={cn(
                'size-3.5 shrink-0 text-ink-3 transition-transform',
                collapsed && '-rotate-90',
              )}
              aria-hidden
            />
            {heading}
          </button>
        ) : (
          heading
        )}

        {meta && <div className="flex shrink-0 items-center gap-2">{meta}</div>}
      </header>

      {!collapsed && <div className="space-y-3 p-4">{children}</div>}
    </section>
  )
}
