import { ClampedProse } from '@/components/common/ClampedProse'
import { CornerDownRight } from 'lucide-react'

import type { PlanBlock, PlanComment, PlanStep } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { BlockWithComments } from '@/components/plan/BlockWithComments'
import { ChangedBadge } from '@/components/plan/ChangedBadge'
import { CommentThread } from '@/components/plan/CommentThread'
import { PlanSection } from '@/components/plan/PlanSection'
import { RiskBadge } from '@/components/plans/RiskBadge'
import { cn } from '@/lib/utils'

interface StepSectionProps {
  step: PlanStep
  index: number
  parents: PlanStep[]
  children: PlanStep[]
  blocks: PlanBlock[]
  comments: PlanComment[]
  canComment: boolean
  canEdit: boolean
  pending: boolean
  changed: boolean
  changedBlockIds: Set<string>
  collapsed: boolean
  onToggle: () => void
  onComment: (anchor: CommentAnchor) => void
  onResolveComment: (commentId: string, reply: string) => void
  onAnswer: (blockId: string, answer: string) => void
  onEditBlock: (block: PlanBlock) => void
}

export function StepSection({
  step,
  index,
  parents,
  children,
  blocks,
  comments,
  canComment,
  canEdit,
  pending,
  changed,
  changedBlockIds,
  collapsed,
  onToggle,
  onComment,
  onResolveComment,
  onAnswer,
  onEditBlock,
}: StepSectionProps) {
  const stepComments = comments.filter(
    (comment) => comment.stepId === step.id && !comment.blockId,
  )

  return (
    <PlanSection
      id={`step-${step.id}`}
      title={step.title}
      collapsed={collapsed}
      onToggle={onToggle}
      lead={
        <span
          className={cn(
            'tabular grid size-5 shrink-0 place-items-center rounded border text-2xs font-semibold',
            step.risk === 'high'
              ? 'border-danger/50 text-danger'
              : 'border-line-strong text-ink-3',
          )}
          aria-hidden
        >
          {index + 1}
        </span>
      }
      meta={
        <>
          {changed && <ChangedBadge />}
          {step.risk !== 'low' && <RiskBadge risk={step.risk} compact />}
        </>
      }
    >
      {step.rationale && (
        <ClampedProse lines={3} className="max-w-prose text-sm text-ink-2">
          {step.rationale}
        </ClampedProse>
      )}

      {(parents.length > 0 || children.length > 0 || step.refs.length > 0) && (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-2xs text-ink-3">
          {parents.length > 0 && (
            <span className="inline-flex items-center gap-1">
              <CornerDownRight className="size-3" aria-hidden />
              after <span className="text-ink-2">{stepNumbers(parents)}</span>
            </span>
          )}
          {children.length > 0 && (
            <span>
              unblocks <span className="text-ink-2">{stepNumbers(children)}</span>
            </span>
          )}
          {step.refs.map((ref) => (
            <span
              key={ref}
              className="rounded border border-line bg-sunken px-1.5 py-0.5 font-mono text-ink-2"
            >
              {ref}
            </span>
          ))}
        </div>
      )}

      {blocks.map((block) => (
        <BlockWithComments
          key={block.id}
          block={block}
          comments={comments.filter((comment) => comment.blockId === block.id)}
          canComment={canComment}
          canEdit={canEdit}
          pending={pending}
          changed={changedBlockIds.has(block.id)}
          onComment={(blockId) => onComment({ kind: 'block', blockId })}
          onResolveComment={onResolveComment}
          onAnswer={onAnswer}
          onEdit={onEditBlock}
        />
      ))}

      <CommentThread
        title="On this step"
        addLabel="Comment on this step"
        comments={stepComments}
        canComment={canComment}
        pending={pending}
        onComment={() => onComment({ kind: 'step', stepId: step.id })}
        onResolve={onResolveComment}
      />
    </PlanSection>
  )
}

function stepNumbers(steps: PlanStep[]): string {
  const numbers = steps.map((step) => step.position + 1).sort((a, b) => a - b)
  return `step${numbers.length > 1 ? 's' : ''} ${numbers.join(', ')}`
}
