import { CircleCheckBig, CircleHelp, FileStack, ListChecks, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'

import type { Plan, PlanStep } from '@/api/types'
import { blastRadius } from '@/lib/blastRadius'
import { RISK_RANK } from '@/lib/status'
import { cn } from '@/lib/utils'

interface CellProps {
  icon: typeof ListChecks
  headline: string
  tone?: string
  children?: ReactNode
}

function Cell({ icon: Icon, headline, tone, children }: CellProps) {
  return (
    <div className="flex min-w-0 flex-1 items-start gap-2.5 px-3 py-2.5">
      <Icon className={cn('mt-0.5 size-4 shrink-0', tone ?? 'text-ink-3')} aria-hidden />
      <div className="min-w-0">
        <p className={cn('text-sm font-medium', tone ?? 'text-ink')}>{headline}</p>
        {children && <div className="mt-0.5 text-2xs text-ink-3">{children}</div>}
      </div>
    </div>
  )
}

interface ReviewBriefProps {
  plan: Plan
  onJumpToQuestions: () => void
  onJumpToStep: (stepId: string) => void
}

/** Overview first: the three questions a reviewer asks before deciding whether to read on. */
export function ReviewBrief({ plan, onJumpToQuestions, onJumpToStep }: ReviewBriefProps) {
  const files = blastRadius(plan)
  const questions = plan.blocks.filter(
    (block) => block.type === 'open_question' && !block.payload.answer,
  ).length
  const unresolved = plan.comments.filter((comment) => !comment.resolved).length
  const waiting = questions + unresolved

  const risky = plan.steps.filter((step) => step.risk === 'high')
  const highest = plan.steps.reduce(
    (worst, step) => (RISK_RANK[step.risk] > RISK_RANK[worst] ? step.risk : worst),
    plan.steps[0]?.risk ?? 'low',
  )

  return (
    <div className="grid grid-cols-1 divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface sm:grid-cols-3 sm:divide-x sm:divide-y-0">
      <Cell
        icon={files.total > 0 ? FileStack : ListChecks}
        headline={
          files.total > 0
            ? `${files.total} ${files.total === 1 ? 'file' : 'files'}`
            : `${plan.steps.length} ${plan.steps.length === 1 ? 'step' : 'steps'}`
        }
      >
        {files.total > 0
          ? [
              files.create && `${files.create} new`,
              files.modify && `${files.modify} modified`,
              files.delete && `${files.delete} deleted`,
            ]
              .filter(Boolean)
              .join(' · ')
          : 'no file map declared'}
      </Cell>

      <Cell
        icon={TriangleAlert}
        headline={
          risky.length > 0
            ? `${risky.length} at high risk`
            : highest === 'med'
              ? 'Medium risk'
              : 'Low risk'
        }
        tone={risky.length > 0 ? 'text-danger' : undefined}
      >
        {risky.length > 0 ? (
          <span className="flex flex-wrap gap-x-1.5">
            {risky.slice(0, 2).map((step) => (
              <StepLink key={step.id} step={step} onJump={onJumpToStep} />
            ))}
            {risky.length > 2 && <span>+{risky.length - 2} more</span>}
          </span>
        ) : (
          `across ${plan.steps.length} ${plan.steps.length === 1 ? 'step' : 'steps'}`
        )}
      </Cell>

      <Cell
        icon={waiting > 0 ? CircleHelp : CircleCheckBig}
        headline={waiting > 0 ? `${waiting} waiting on you` : 'Nothing waiting on you'}
        tone={waiting > 0 ? 'text-question' : 'text-success'}
      >
        {waiting > 0 ? (
          <button
            type="button"
            onClick={onJumpToQuestions}
            className="underline decoration-dotted underline-offset-2 hover:text-ink-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            {[
              questions && `${questions} open ${questions === 1 ? 'question' : 'questions'}`,
              unresolved && `${unresolved} unresolved`,
            ]
              .filter(Boolean)
              .join(' · ')}
          </button>
        ) : (
          'every question answered'
        )}
      </Cell>
    </div>
  )
}

function StepLink({ step, onJump }: { step: PlanStep; onJump: (stepId: string) => void }) {
  return (
    <button
      type="button"
      onClick={() => onJump(step.id)}
      className="max-w-[14rem] truncate underline decoration-dotted underline-offset-2 hover:text-ink-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      {step.title}
    </button>
  )
}
