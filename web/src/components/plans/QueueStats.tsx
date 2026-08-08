import { CircleHelp, Inbox, MessageSquare, type LucideIcon } from 'lucide-react'
import { Link } from 'react-router-dom'

import type { PlanSummary } from '@/api/types'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { planListHref } from '@/hooks/usePlanFilters'
import { NEEDS_REVIEW } from '@/lib/status'
import { cn } from '@/lib/utils'

interface TileProps {
  icon: LucideIcon
  value: number
  label: string
  accent: string
  to?: string
}

function Tile({ icon: Icon, value, label, accent, to }: TileProps) {
  const body = (
    <>
      <span className={cn('grid size-8 shrink-0 place-items-center rounded-lg border', accent)}>
        <Icon className="size-4" aria-hidden />
      </span>
      <span className="min-w-0">
        <span className="tabular block text-xl font-semibold leading-none tracking-tight text-ink">
          {value}
        </span>
        <span className="mt-1 block truncate text-xs text-ink-3">{label}</span>
      </span>
    </>
  )

  const className = cn(
    'flex items-center gap-3 rounded-xl border border-line bg-surface px-3.5 py-3 transition-colors',
    to && 'hover:border-line-strong hover:bg-raised/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
  )

  return to ? (
    <Link to={to} className={className}>
      {body}
    </Link>
  ) : (
    <div className={className}>{body}</div>
  )
}

export function QueueStats({ plans }: { plans: PlanSummary[] }) {
  const project = useCurrentProject()
  const awaiting = plans.filter((plan) => NEEDS_REVIEW.includes(plan.status)).length
  const questions = plans.reduce((total, plan) => total + plan.openQuestions, 0)
  const comments = plans.reduce((total, plan) => total + plan.unresolvedComments, 0)

  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
      <Tile
        icon={Inbox}
        value={awaiting}
        label="Awaiting your review"
        accent="border-brand/30 bg-brand-soft text-brand-hi"
        to={planListHref(NEEDS_REVIEW, project)}
      />
      <Tile
        icon={CircleHelp}
        value={questions}
        label="Open questions"
        accent="border-question/30 bg-question-soft text-question"
      />
      <Tile
        icon={MessageSquare}
        value={comments}
        label="Unresolved comments"
        accent="border-line bg-raised text-ink-2"
      />
    </div>
  )
}
