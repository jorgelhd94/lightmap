import { FileText } from 'lucide-react'
import { useMemo, useState } from 'react'

import type { Plan, PlanBlock } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { Markdown } from '@/components/common/Markdown'
import { BlockWithComments } from '@/components/plan/BlockWithComments'
import { CommentThread } from '@/components/plan/CommentThread'
import { OpenQuestionsSection } from '@/components/plan/OpenQuestionsSection'
import { PlanMetrics } from '@/components/plan/PlanMetrics'
import { PlanTOC, type TocEntry } from '@/components/plan/PlanTOC'
import { StepOverview } from '@/components/plan/StepOverview'
import { StepSection } from '@/components/plan/StepSection'
import { useActiveSection } from '@/hooks/useActiveSection'
import { languageOverride } from '@/lib/language'

interface PlanDocumentProps {
  plan: Plan
  pending: boolean
  onComment: (anchor: CommentAnchor) => void
  onResolveComment: (commentId: string, reply: string) => void
  onAnswer: (blockId: string, answer: string) => void
  onEditBlock: (block: PlanBlock) => void
}

export function PlanDocument({
  plan,
  pending,
  onComment,
  onResolveComment,
  onAnswer,
  onEditBlock,
}: PlanDocumentProps) {
  const [scroller, setScroller] = useState<HTMLDivElement | null>(null)

  const planBlocks = plan.blocks.filter((block) => !block.stepId)
  const planComments = plan.comments.filter((comment) => !comment.stepId && !comment.blockId)
  const questions = unansweredQuestions(plan.blocks)

  const sectionIds = useMemo(
    () => ['overview', ...plan.steps.map((step) => `step-${step.id}`), 'open-questions'],
    [plan.steps],
  )
  const activeId = useActiveSection(sectionIds, scroller)
  const activeStepId = activeId?.startsWith('step-') ? activeId.slice(5) : null

  const tocEntries = useMemo<TocEntry[]>(
    () => [
      { id: 'overview', label: 'Overview' },
      ...plan.steps.map((step, index) => ({
        id: `step-${step.id}`,
        label: step.title,
        ordinal: index + 1,
        badge: openCountFor(plan, step.id),
        tone: 'brand' as const,
      })),
      {
        id: 'open-questions',
        label: 'Open questions',
        badge: questions.length + plan.comments.filter((comment) => !comment.resolved).length,
        tone: 'question' as const,
      },
    ],
    [plan, questions.length],
  )

  const jumpTo = (id: string) => {
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  return (
    <div ref={setScroller} className="h-full overflow-y-auto">
      <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-x-10 px-6 pb-32 pt-8 lg:grid-cols-[minmax(0,1fr)_14rem]">
        {/* The prose is in whatever language the reviewer asked for, so it
            carries its own lang for hyphenation and screen readers. */}
        <article className="min-w-0 space-y-8" lang={languageOverride(plan.language)}>
          <section id="overview" className="relative scroll-mt-6 space-y-4 pl-11">
            <span className="absolute -bottom-8 left-[0.9375rem] top-9 w-px bg-line" aria-hidden />
            <span
              className="absolute left-0 top-0 grid size-8 place-items-center rounded-full border border-line-strong bg-canvas text-ink-3"
              aria-hidden
            >
              <FileText className="size-3.5" />
            </span>

            <header className="min-h-8">
              <h2 className="text-base font-semibold tracking-tight text-ink">Overview</h2>
              {plan.summary && (
                <Markdown className="mt-2 max-w-prose text-sm text-ink-2">{plan.summary}</Markdown>
              )}
            </header>

            <PlanMetrics plan={plan} onJumpToQuestions={() => jumpTo('open-questions')} />

            <StepOverview
              steps={plan.steps}
              activeStepId={activeStepId}
              onJumpToStep={(stepId) => jumpTo(`step-${stepId}`)}
            />

            {planBlocks.map((block) => (
              <BlockWithComments
                key={block.id}
                block={block}
                comments={plan.comments.filter((comment) => comment.blockId === block.id)}
                canComment={plan.actions.canComment}
                canEdit={plan.actions.canEditBlocks}
                pending={pending}
                onComment={(blockId) => onComment({ kind: 'block', blockId })}
                onResolveComment={onResolveComment}
                onAnswer={onAnswer}
                onEdit={onEditBlock}
              />
            ))}

            <CommentThread
              title="On the plan as a whole"
              addLabel="Comment on the plan as a whole"
              comments={planComments}
              canComment={plan.actions.canComment}
              pending={pending}
              onComment={() => onComment({ kind: 'plan' })}
              onResolve={onResolveComment}
            />
          </section>

          {plan.steps.map((step, index) => (
            <StepSection
              key={step.id}
              step={step}
              index={index}
              isLast={index === plan.steps.length - 1}
              parents={plan.steps.filter((candidate) => step.parentIds.includes(candidate.id))}
              children={plan.steps.filter((candidate) => candidate.parentIds.includes(step.id))}
              blocks={plan.blocks.filter((block) => block.stepId === step.id)}
              comments={plan.comments}
              canComment={plan.actions.canComment}
              canEdit={plan.actions.canEditBlocks}
              pending={pending}
              onComment={onComment}
              onResolveComment={onResolveComment}
              onAnswer={onAnswer}
              onEditBlock={onEditBlock}
            />
          ))}

          <OpenQuestionsSection
            questions={questions}
            comments={plan.comments}
            pending={pending}
            onJumpToBlock={(blockId) => {
              const owner = plan.blocks.find((block) => block.id === blockId)
              jumpTo(owner?.stepId ? `step-${owner.stepId}` : 'overview')
            }}
            onResolveComment={onResolveComment}
          />
        </article>

        <aside className="hidden lg:block">
          <div className="sticky top-6">
            <PlanTOC entries={tocEntries} activeId={activeId} onJump={jumpTo} />
          </div>
        </aside>
      </div>
    </div>
  )
}

function unansweredQuestions(blocks: PlanBlock[]): PlanBlock[] {
  return blocks.filter((block) => block.type === 'open_question' && !block.payload.answer)
}

function openCountFor(plan: Plan, stepId: string): number {
  const questions = plan.blocks.filter(
    (block) => block.stepId === stepId && block.type === 'open_question' && !block.payload.answer,
  ).length
  const comments = plan.comments.filter(
    (comment) => comment.stepId === stepId && !comment.resolved,
  ).length
  return questions + comments
}
