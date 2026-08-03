import { CircleHelp, GitBranch, ListChecks, MessageSquare } from 'lucide-react'
import { Link } from 'react-router-dom'

import type { PlanSummary } from '@/api/types'
import { RiskBadge } from '@/components/plans/RiskBadge'
import { SignalPill } from '@/components/plans/SignalPill'
import { StatusBadge } from '@/components/plans/StatusBadge'
import { NEEDS_REVIEW, STATUS_META } from '@/lib/status'
import { relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

export function PlanRow({ plan }: { plan: PlanSummary }) {
  const meta = STATUS_META[plan.status]
  const waiting = NEEDS_REVIEW.includes(plan.status)

  return (
    <Link
      to={`/plans/${plan.id}`}
      className="group relative flex items-center gap-4 px-4 py-3 outline-none transition-colors hover:bg-raised/45 focus-visible:bg-raised/45 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
    >
      <span
        className={cn(
          'absolute inset-y-0 left-0 w-0.5 transition-opacity',
          meta.dot,
          waiting ? 'opacity-100' : 'opacity-0 group-hover:opacity-40',
        )}
        aria-hidden
      />

      <div className="min-w-0 flex-1 space-y-1.5">
        <div className="flex min-w-0 items-center gap-2">
          <h3 className="truncate text-sm font-medium text-ink group-hover:text-white">
            {plan.title}
          </h3>
          <StatusBadge status={plan.status} compact />
        </div>

        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-3">
          <span className="inline-flex items-center gap-1.5 text-ink-2">
            <GitBranch className="size-3.5 text-ink-3" aria-hidden />
            {plan.sourceName}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <ListChecks className="size-3.5" aria-hidden />
            {plan.stepCount} step{plan.stepCount === 1 ? '' : 's'}
          </span>
          <span className="hidden sm:inline">
            {plan.createdByName || plan.createdBy} ·{' '}
            {plan.archivedAt
              ? `archived ${relativeTime(plan.archivedAt)}`
              : relativeTime(plan.updatedAt)}
          </span>
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-1.5">
        <SignalPill
          icon={CircleHelp}
          count={plan.openQuestions}
          label="open question"
          className="border-question/30 bg-question-soft text-question"
        />
        <SignalPill
          icon={MessageSquare}
          count={plan.unresolvedComments}
          label="unresolved comment"
          className="border-brand/30 bg-brand-soft text-brand-hi"
        />
        <RiskBadge risk={plan.highestRisk} compact className="hidden md:inline-flex" />
      </div>
    </Link>
  )
}
