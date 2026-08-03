import { ArrowUpRight, CircleCheck, CircleHelp } from 'lucide-react'

import type { PlanBlock, PlanComment, PlanStep } from '@/api/types'
import { CommentList } from '@/components/comments/CommentList'

interface OpenQuestionsSectionProps {
  questions: PlanBlock[]
  steps: PlanStep[]
  comments: PlanComment[]
  pending: boolean
  onJumpToBlock: (blockId: string) => void
  onResolveComment: (commentId: string, reply: string) => void
}

export function OpenQuestionsSection({
  questions,
  steps,
  comments,
  pending,
  onJumpToBlock,
  onResolveComment,
}: OpenQuestionsSectionProps) {
  const unresolved = comments.filter((comment) => !comment.resolved)
  const clear = questions.length === 0 && unresolved.length === 0

  return (
    <section id="open-questions" className="scroll-mt-6 space-y-3 pl-11">
      <header>
        <h2 className="text-base font-semibold tracking-tight text-ink">Open questions</h2>
        <p className="mt-1 text-sm text-ink-3">
          Everything still waiting on a decision, collected in one place.
        </p>
      </header>

      {clear ? (
        <p className="flex items-center gap-2 rounded-lg border border-line bg-surface px-4 py-3 text-sm text-ink-3">
          <CircleCheck className="size-4 text-success" aria-hidden />
          Nothing outstanding.
        </p>
      ) : (
        <div className="space-y-4">
          {questions.length > 0 && (
            <ul className="space-y-2">
              {questions.map((block) => (
                <li key={block.id}>
                  <button
                    type="button"
                    onClick={() => onJumpToBlock(block.id)}
                    className="group flex w-full items-start gap-3 rounded-lg border border-question/30 bg-question-soft/60 px-3.5 py-3 text-left transition-colors hover:border-question/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    <CircleHelp className="mt-0.5 size-4 shrink-0 text-question" aria-hidden />
                    <span className="min-w-0 flex-1">
                      <span className="block text-sm text-ink">
                        {block.type === 'open_question' ? block.payload.q : ''}
                      </span>
                      <span className="mt-1 block text-2xs text-question">
                        {stepLabel(steps, block.stepId)}
                      </span>
                    </span>
                    <ArrowUpRight className="mt-0.5 size-3.5 shrink-0 text-ink-3 opacity-0 transition-opacity group-hover:opacity-100" aria-hidden />
                  </button>
                </li>
              ))}
            </ul>
          )}

          {unresolved.length > 0 && (
            <div className="space-y-2">
              <h3 className="text-2xs font-medium uppercase tracking-wider text-ink-3">
                Unresolved feedback
              </h3>
              <CommentList comments={unresolved} pending={pending} onResolve={onResolveComment} />
            </div>
          )}
        </div>
      )}
    </section>
  )
}

function stepLabel(steps: PlanStep[], stepId: string): string {
  if (!stepId) return "On the plan as a whole"
  const step = steps.find((candidate) => candidate.id === stepId)
  return step ? `Step ${step.position + 1} · ${step.title}` : "On the plan as a whole"
}
