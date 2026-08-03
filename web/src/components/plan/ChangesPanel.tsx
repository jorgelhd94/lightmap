import { GitCompareArrows, Minus, Pencil, Plus } from 'lucide-react'

import type { PlanChange } from '@/api/types'
import { changeLabel, changeTarget, changeTone } from '@/lib/changes'
import { cn } from '@/lib/utils'

const TONE = {
  added: { icon: Plus, className: 'text-success' },
  removed: { icon: Minus, className: 'text-danger' },
  edited: { icon: Pencil, className: 'text-brand-hi' },
} as const

interface ChangesPanelProps {
  changes: PlanChange[]
  onJumpToStep: (stepId: string) => void
}

export function ChangesPanel({ changes, onJumpToStep }: ChangesPanelProps) {
  if (changes.length === 0) return null

  return (
    <section
      id="changes"
      className="scroll-mt-6 rounded-xl border border-brand/30 bg-brand-soft/30 p-4"
    >
      <header className="flex items-center gap-2">
        <GitCompareArrows className="size-4 text-brand-hi" aria-hidden />
        <h2 className="text-sm font-semibold tracking-tight text-ink">
          {changes.length} {changes.length === 1 ? 'change' : 'changes'} since your review
        </h2>
      </header>

      <ol className="mt-3 space-y-1">
        {changes.map((change, index) => (
          <ChangeRow
            key={change.id}
            change={change}
            showTarget={changeTarget(change) !== changeTarget(changes[index - 1] ?? change) || index === 0}
            onJump={onJumpToStep}
          />
        ))}
      </ol>
    </section>
  )
}

function ChangeRow({
  change,
  showTarget,
  onJump,
}: {
  change: PlanChange
  showTarget: boolean
  onJump: (stepId: string) => void
}) {
  const { icon: Icon, className } = TONE[changeTone(change.kind)]
  const rewrite = change.before && change.after

  return (
    <li>
      <button
        type="button"
        onClick={() => onJump(change.stepId ?? '')}
        className="flex w-full items-start gap-2 rounded-md px-2 py-1.5 text-left transition-colors hover:bg-raised focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <Icon className={cn('mt-0.5 size-3.5 shrink-0', className)} aria-hidden />

        <span className="min-w-0 flex-1">
          <span className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-xs font-medium text-ink">{changeLabel(change)}</span>
            {showTarget && (
              <span className="truncate text-2xs text-ink-3">{changeTarget(change)}</span>
            )}
          </span>

          {rewrite && (
            <span className="mt-0.5 block truncate text-2xs text-ink-3">
              <s className="decoration-danger/60">{change.before}</s>{' '}
              <span className="text-ink-2">→ {change.after}</span>
            </span>
          )}
        </span>
      </button>
    </li>
  )
}
