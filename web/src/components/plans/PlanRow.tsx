import { CircleHelp, GitBranch, LayoutList, MessageSquare } from 'lucide-react'
import { Link } from 'react-router-dom'

import type { PlanSummary } from '@/api/types'
import { PlanActionsMenu } from '@/components/plans/PlanActionsMenu'
import { AlertBadge } from '@/components/plans/AlertBadge'
import { SignalPill } from '@/components/plans/SignalPill'
import { StatusBadge } from '@/components/plans/StatusBadge'
import { NEEDS_REVIEW, STATUS_META } from '@/lib/status'
import { relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

export function PlanRow({ plan }: { plan: PlanSummary }) {
  const meta = STATUS_META[plan.status]
  const waiting = NEEDS_REVIEW.includes(plan.status)

  return (
    <div className="group relative flex items-center gap-4 px-4 py-3 transition-colors hover:bg-raised/45 focus-within:bg-raised/45">
      {/* An overlay link keeps the row one click target without nesting the menu button inside an anchor. */}
      <Link
        to={`/plans/${plan.id}`}
        className="absolute inset-0 outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
      >
        <span className="sr-only">{plan.title}</span>
      </Link>

      <span
        className={cn(
          'absolute inset-y-0 left-0 w-0.5 transition-opacity',
          meta.dot,
          waiting ? 'opacity-100' : 'opacity-0 group-hover:opacity-40',
        )}
        aria-hidden
      />

      <div className="pointer-events-none relative min-w-0 flex-1 space-y-1.5">
        <div className="flex min-w-0 items-center gap-2">
          <h3 className="truncate text-sm font-medium text-ink group-hover:text-white">
            {plan.title}
          </h3>
          <StatusBadge status={plan.status} compact />
        </div>

        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-3">
          <span className="inline-flex items-center gap-1.5 text-ink-2">
            <GitBranch className="size-3.5 text-ink-3" aria-hidden />
            {plan.projectName}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <LayoutList className="size-3.5" aria-hidden />
            {plan.blockCount} block{plan.blockCount === 1 ? '' : 's'}
          </span>
          <span className="hidden sm:inline">
            {plan.createdByName || plan.createdBy} ·{' '}
            {plan.archivedAt
              ? `archived ${relativeTime(plan.archivedAt)}`
              : relativeTime(plan.updatedAt)}
          </span>
        </div>
      </div>

      <div className="pointer-events-none relative flex shrink-0 items-center gap-1.5">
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
        {/* No risk block is no assessment, and an empty slot says that better than a "Low" badge. */}
        {plan.alert && (
          <AlertBadge tone={plan.alert} compact className="hidden md:inline-flex" />
        )}
      </div>

      <div className="relative shrink-0">
        <PlanActionsMenu
          planId={plan.id}
          title={plan.title}
          archived={Boolean(plan.archivedAt)}
          blockCount={plan.blockCount}
          className="opacity-0 focus-visible:opacity-100 group-hover:opacity-100 data-[state=open]:opacity-100"
        />
      </div>
    </div>
  )
}
