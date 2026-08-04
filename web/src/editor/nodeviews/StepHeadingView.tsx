import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import { Markdown } from '@/components/common/Markdown'
import { CommentGutter } from '@/editor/nodeviews/CommentGutter'
import { usePlanDoc } from '@/editor/PlanDocContext'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

export function StepHeadingView({ node }: NodeViewProps) {
  const stepId = String(node.attrs.stepId ?? '')
  const ordinal = Number(node.attrs.ordinal ?? 1)
  const { step, plan, isChangedStep, commentsFor, onComment, jumpToStep } = usePlanDoc()

  const current = step(stepId)
  if (!current) return <NodeViewWrapper as="div" className="lm-node group/node" />

  const parents = plan.steps.filter((candidate) => current.parentIds.includes(candidate.id))
  const risk = RISK_META[current.risk]

  return (
    <NodeViewWrapper
      as="section"
      id={`step-${stepId}`}
      className="lm-node group/node mt-14 scroll-mt-6 border-t border-line pt-6"
      data-changed={isChangedStep(stepId) || undefined}
    >
      <CommentGutter
        count={commentsFor({ stepId }).length}
        canComment={plan.actions.canComment}
        onComment={() => onComment({ kind: 'step', stepId })}
      />

      <h2 className="text-[1.375rem] font-semibold leading-snug text-ink">
        <span className="tabular mr-2 text-ink-3">{ordinal}.</span>
        {current.title}
      </h2>

      {/* Not uppercased: a parent's title reads as a title, and shouting it makes it unreadable. */}
      <p className="mt-1.5 flex flex-wrap items-center gap-x-2 text-2xs text-ink-3">
        {current.risk !== 'low' && (
          <span className={cn('uppercase tracking-wide', risk.text)}>{risk.label}</span>
        )}
        {parents.length > 0 && (
          <span>
            after{' '}
            {parents.map((parent, index) => (
              <button
                key={parent.id}
                type="button"
                onClick={() => jumpToStep(parent.id)}
                className="underline decoration-dotted underline-offset-2 hover:text-ink-2"
              >
                {index > 0 && ', '}
                {parent.title}
              </button>
            ))}
          </span>
        )}
        {current.refs.map((ref) => (
          <span key={ref} className="font-mono">
            {ref}
          </span>
        ))}
      </p>

      {current.rationale && (
        <Markdown className={cn('mt-2 text-doc text-ink-2')}>{current.rationale}</Markdown>
      )}
    </NodeViewWrapper>
  )
}
