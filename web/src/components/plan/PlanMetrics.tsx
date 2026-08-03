import { CircleHelp, Layers, ListChecks, MessageSquare, type LucideIcon } from 'lucide-react'

import type { Plan } from '@/api/types'
import { RiskBadge } from '@/components/plans/RiskBadge'
import { RISK_RANK } from '@/lib/status'
import { cn } from '@/lib/utils'

interface MetricProps {
  icon: LucideIcon
  value: number
  label: string
  tone?: string
  onClick?: () => void
}

function Metric({ icon: Icon, value, label, tone, onClick }: MetricProps) {
  const content = (
    <>
      <Icon className={cn('size-3.5 shrink-0', tone ?? 'text-ink-3')} aria-hidden />
      <span className={cn('tabular font-medium', tone ?? 'text-ink')}>{value}</span>
      <span className="text-ink-3">{label}</span>
    </>
  )

  return onClick ? (
    <button
      type="button"
      onClick={onClick}
      className="inline-flex items-center gap-1.5 rounded-md px-1.5 py-0.5 text-xs transition-colors hover:bg-raised focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      {content}
    </button>
  ) : (
    <span className="inline-flex items-center gap-1.5 px-1.5 py-0.5 text-xs">{content}</span>
  )
}

interface PlanMetricsProps {
  plan: Plan
  onJumpToQuestions: () => void
}

/** The one-line answer to "how much is left on this plan before I can decide". */
export function PlanMetrics({ plan, onJumpToQuestions }: PlanMetricsProps) {
  const questions = plan.blocks.filter(
    (block) => block.type === 'open_question' && !block.payload.answer,
  ).length
  const unresolved = plan.comments.filter((comment) => !comment.resolved).length
  const highestRisk = plan.steps.reduce(
    (worst, step) => (RISK_RANK[step.risk] > RISK_RANK[worst] ? step.risk : worst),
    plan.steps[0]?.risk ?? 'low',
  )

  return (
    <div className="flex flex-wrap items-center gap-x-1 gap-y-2 rounded-lg border border-line bg-surface px-2 py-1.5">
      <Metric icon={ListChecks} value={plan.steps.length} label="steps" />
      <span className="h-4 w-px bg-line" aria-hidden />
      <Metric icon={Layers} value={plan.blocks.length} label="blocks" />
      <span className="h-4 w-px bg-line" aria-hidden />
      <Metric
        icon={CircleHelp}
        value={questions}
        label="open"
        tone={questions > 0 ? 'text-question' : undefined}
        onClick={questions > 0 ? onJumpToQuestions : undefined}
      />
      <span className="h-4 w-px bg-line" aria-hidden />
      <Metric
        icon={MessageSquare}
        value={unresolved}
        label="unresolved"
        tone={unresolved > 0 ? 'text-brand-hi' : undefined}
        onClick={unresolved > 0 ? onJumpToQuestions : undefined}
      />

      {plan.steps.length > 0 && (
        <>
          <span className="ml-auto" aria-hidden />
          <RiskBadge risk={highestRisk} />
        </>
      )}
    </div>
  )
}
