import { CornerDownRight } from 'lucide-react'

import type { PlanBlock, PlanComment, PlanStep } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { Markdown } from '@/components/common/Markdown'
import { BlockWithComments } from '@/components/plan/BlockWithComments'
import { CommentThread } from '@/components/plan/CommentThread'
import { RiskBadge } from '@/components/plans/RiskBadge'
import { cn } from '@/lib/utils'

interface StepSectionProps {
  step: PlanStep
  index: number
  isLast: boolean
  parents: PlanStep[]
  children: PlanStep[]
  blocks: PlanBlock[]
  comments: PlanComment[]
  canComment: boolean
  canEdit: boolean
  pending: boolean
  onComment: (anchor: CommentAnchor) => void
  onResolveComment: (commentId: string, reply: string) => void
  onAnswer: (blockId: string, answer: string) => void
  onEditBlock: (block: PlanBlock) => void
}

// The numbered node and the line running out of its bottom are what turn a
// stack of headings into a visible order of work.
export function StepSection({
  step,
  index,
  isLast,
  parents,
  children,
  blocks,
  comments,
  canComment,
  canEdit,
  pending,
  onComment,
  onResolveComment,
  onAnswer,
  onEditBlock,
}: StepSectionProps) {
  const stepComments = comments.filter(
    (comment) => comment.stepId === step.id && !comment.blockId,
  )

  return (
    <section id={`step-${step.id}`} className="relative scroll-mt-6 pl-11">
      {!isLast && (
        <span className="absolute -bottom-8 left-[0.9375rem] top-9 w-px bg-line" aria-hidden />
      )}

      <span
        className={cn(
          'absolute left-0 top-0 grid size-8 place-items-center rounded-full border bg-canvas text-xs font-semibold text-ink-2',
          step.risk === 'high' ? 'border-danger/50' : 'border-line-strong',
        )}
        aria-hidden
      >
        {index + 1}
      </span>

      <header className="space-y-2.5">
        <div className="flex min-h-8 flex-wrap items-center gap-2">
          <h2 className="text-base font-semibold leading-snug tracking-tight text-ink">
            {step.title}
          </h2>
          <span className="font-mono text-2xs text-ink-3">{step.id}</span>
          {step.risk !== 'low' && <RiskBadge risk={step.risk} compact />}
        </div>

        {step.rationale && (
          <Markdown className="max-w-prose text-sm text-ink-2">{step.rationale}</Markdown>
        )}

        {(parents.length > 0 || children.length > 0 || step.refs.length > 0) && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-2xs text-ink-3">
            {parents.length > 0 && (
              <span className="inline-flex items-center gap-1">
                <CornerDownRight className="size-3" aria-hidden />
                after{' '}
                <span className="font-mono text-ink-2">{parents.map((s) => s.id).join(', ')}</span>
              </span>
            )}
            {children.length > 0 && (
              <span>
                unblocks{' '}
                <span className="font-mono text-ink-2">{children.map((s) => s.id).join(', ')}</span>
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
      </header>

      <div className="mt-4 space-y-3">
        {blocks.map((block) => (
          <BlockWithComments
            key={block.id}
            block={block}
            comments={comments.filter((comment) => comment.blockId === block.id)}
            canComment={canComment}
            canEdit={canEdit}
            pending={pending}
            onComment={(blockId) => onComment({ kind: 'block', blockId })}
            onResolveComment={onResolveComment}
            onAnswer={onAnswer}
            onEdit={onEditBlock}
          />
        ))}
      </div>

      <div className="mt-3">
        <CommentThread
          title="On this step"
          addLabel="Comment on this step"
          comments={stepComments}
          canComment={canComment}
          pending={pending}
          onComment={() => onComment({ kind: 'step', stepId: step.id })}
          onResolve={onResolveComment}
        />
      </div>
    </section>
  )
}
