import type { ReactNode } from 'react'

import type { Plan } from '@/api/types'
import { blastRadius } from '@/lib/blastRadius'
import { RISK_META, RISK_RANK } from '@/lib/status'
import { cn } from '@/lib/utils'

interface ReviewBriefProps {
  plan: Plan
  onJumpToStep: (stepId: string) => void
}

/**
 * Overview first, but as one line rather than a panel. What is protected is the derivation — no
 * amount of prose can inflate it — not the box it used to sit in.
 */
export function ReviewBrief({ plan, onJumpToStep }: ReviewBriefProps) {
  const files = blastRadius(plan)
  const questions = plan.blocks.filter(
    (block) => block.type === 'open_question' && !block.payload.answer,
  ).length
  const unresolved = plan.comments.filter((comment) => !comment.resolved).length

  const highest = plan.steps.reduce(
    (worst, step) => (RISK_RANK[step.risk] > RISK_RANK[worst] ? step.risk : worst),
    plan.steps[0]?.risk ?? 'low',
  )
  const riskiest = plan.steps.find((step) => step.risk === highest)

  const segments: ReactNode[] = []
  if (files.total > 0) segments.push(plural(files.total, 'file'))
  segments.push(plural(plan.steps.length, 'step'))

  if (highest !== 'low' && riskiest) {
    segments.push(
      <button
        key="risk"
        type="button"
        onClick={() => onJumpToStep(riskiest.id)}
        className={cn('underline decoration-dotted underline-offset-2', RISK_META[highest].text)}
      >
        highest risk {RISK_META[highest].label.toLowerCase()}
      </button>,
    )
  }
  if (questions > 0) {
    segments.push(
      <span key="q" className="text-question">
        {plural(questions, 'open question')}
      </span>,
    )
  }
  if (unresolved > 0) {
    segments.push(
      <span key="c" className="text-brand-hi">
        {unresolved} unresolved
      </span>,
    )
  }

  return (
    <p className="mt-4 flex flex-wrap items-center gap-x-2 text-sm text-ink-3">
      {segments.map((segment, index) => (
        <span key={index} className="flex items-center gap-x-2">
          {index > 0 && <span aria-hidden>·</span>}
          {segment}
        </span>
      ))}
    </p>
  )
}

function plural(count: number, noun: string): string {
  return `${count} ${count === 1 ? noun : `${noun}s`}`
}
