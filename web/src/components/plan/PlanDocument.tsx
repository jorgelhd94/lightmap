import { ChevronsDownUp, ChevronsUpDown } from 'lucide-react'
import { useCallback, useMemo, useState } from 'react'

import type { Plan, PlanBlock } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { ClampedProse } from '@/components/common/ClampedProse'
import { BlockWithComments } from '@/components/plan/BlockWithComments'
import { ChangesPanel } from '@/components/plan/ChangesPanel'
import { CommentThread } from '@/components/plan/CommentThread'
import { OpenQuestionsSection } from '@/components/plan/OpenQuestionsSection'
import { ReviewBrief } from '@/components/plan/ReviewBrief'
import { PlanSection } from '@/components/plan/PlanSection'
import { PlanTOC, type TocEntry } from '@/components/plan/PlanTOC'
import { StepOverview } from '@/components/plan/StepOverview'
import { StepSection } from '@/components/plan/StepSection'
import { Button } from '@/components/ui/button'
import { useActiveSection } from '@/hooks/useActiveSection'
import { changedBlockIds, changedStepIds } from '@/lib/changes'
import { languageOverride } from '@/lib/language'
import { planSections } from '@/lib/planSections'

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
  const [collapsed, setCollapsed] = useState<ReadonlySet<string>>(new Set())

  const planComments = plan.comments.filter((comment) => !comment.stepId && !comment.blockId)
  const questions = unansweredQuestions(plan.blocks)
  const sections = useMemo(
    () => planSections(plan.blocks.filter((block) => !block.stepId)),
    [plan.blocks],
  )

  const changes = plan.changes ?? []
  const touchedSteps = useMemo(() => changedStepIds(changes), [changes])
  const touchedBlocks = useMemo(() => changedBlockIds(changes), [changes])

  const sectionIds = useMemo(
    () => [
      'overview',
      ...(changes.length > 0 ? ['changes'] : []),
      ...sections.map((section) => section.id),
      ...plan.steps.map((step) => `step-${step.id}`),
      'open-questions',
    ],
    [changes.length, sections, plan.steps],
  )
  const activeId = useActiveSection(sectionIds, scroller)
  const activeStepId = activeId?.startsWith('step-') ? activeId.slice(5) : null

  const tocEntries = useMemo<TocEntry[]>(
    () => [
      { id: 'overview', label: 'Overview' },
      ...(changes.length > 0
        ? [{ id: 'changes', label: 'What changed', badge: changes.length, tone: 'brand' as const }]
        : []),
      ...sections.map((section) => ({ id: section.id, label: section.label })),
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
    [plan, sections, changes.length, questions.length],
  )

  const jumpTo = useCallback((id: string) => {
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, [])

  const jumpToStep = useCallback(
    (stepId: string) => jumpTo(stepId ? `step-${stepId}` : 'overview'),
    [jumpTo],
  )

  const toggle = (id: string) =>
    setCollapsed((current) => {
      const next = new Set(current)
      if (!next.delete(id)) next.add(id)
      return next
    })

  const allCollapsed = collapsed.size >= plan.steps.length && plan.steps.length > 0
  const toggleAll = () =>
    setCollapsed(allCollapsed ? new Set() : new Set(plan.steps.map((step) => `step-${step.id}`)))

  return (
    <div ref={setScroller} className="h-full overflow-y-auto">
      <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-x-10 px-6 pb-32 pt-6 lg:grid-cols-[minmax(0,1fr)_14rem]">
        <article className="min-w-0 space-y-4" lang={languageOverride(plan.language)}>
          <PlanSection id="overview" title="Overview">
            <ReviewBrief
              plan={plan}
              onJumpToQuestions={() => jumpTo('open-questions')}
              onJumpToStep={jumpToStep}
            />

            {plan.summary && (
              <ClampedProse lines={4} className="max-w-prose text-sm text-ink-2">
                {plan.summary}
              </ClampedProse>
            )}

            <StepOverview
              steps={plan.steps}
              activeStepId={activeStepId}
              onJumpToStep={jumpToStep}
            />

            <CommentThread
              title="On the plan as a whole"
              addLabel="Comment on the plan as a whole"
              comments={planComments}
              canComment={plan.actions.canComment}
              pending={pending}
              onComment={() => onComment({ kind: 'plan' })}
              onResolve={onResolveComment}
            />
          </PlanSection>

          <ChangesPanel changes={changes} onJumpToStep={jumpToStep} />

          {sections.map((section) => (
            <PlanSection
              key={section.id}
              id={section.id}
              title={section.label}
              collapsed={collapsed.has(section.id)}
              onToggle={() => toggle(section.id)}
            >
              {section.blocks.map((block) => (
                <BlockWithComments
                  key={block.id}
                  block={block}
                  comments={plan.comments.filter((comment) => comment.blockId === block.id)}
                  canComment={plan.actions.canComment}
                  canEdit={plan.actions.canEditBlocks}
                  pending={pending}
                  changed={touchedBlocks.has(block.id)}
                  onComment={(blockId) => onComment({ kind: 'block', blockId })}
                  onResolveComment={onResolveComment}
                  onAnswer={onAnswer}
                  onEdit={onEditBlock}
                />
              ))}
            </PlanSection>
          ))}

          {plan.steps.length > 0 && (
            <div className="flex items-center justify-between px-1 pt-2">
              <h2 className="text-2xs font-medium uppercase tracking-wider text-ink-3">
                Implementation steps
              </h2>
              <Button
                variant="ghost"
                size="sm"
                onClick={toggleAll}
                className="h-6 gap-1 px-1.5 text-2xs text-ink-3 hover:text-ink"
              >
                {allCollapsed ? (
                  <ChevronsUpDown className="size-3" />
                ) : (
                  <ChevronsDownUp className="size-3" />
                )}
                {allCollapsed ? 'Expand all' : 'Collapse all'}
              </Button>
            </div>
          )}

          {plan.steps.map((step, index) => (
            <StepSection
              key={step.id}
              step={step}
              index={index}
              parents={plan.steps.filter((candidate) => step.parentIds.includes(candidate.id))}
              children={plan.steps.filter((candidate) => candidate.parentIds.includes(step.id))}
              blocks={plan.blocks.filter((block) => block.stepId === step.id)}
              comments={plan.comments}
              canComment={plan.actions.canComment}
              canEdit={plan.actions.canEditBlocks}
              pending={pending}
              changed={touchedSteps.has(step.id)}
              changedBlockIds={touchedBlocks}
              collapsed={collapsed.has(`step-${step.id}`)}
              onToggle={() => toggle(`step-${step.id}`)}
              onComment={onComment}
              onResolveComment={onResolveComment}
              onAnswer={onAnswer}
              onEditBlock={onEditBlock}
            />
          ))}

          <OpenQuestionsSection
            questions={questions}
            steps={plan.steps}
            comments={plan.comments}
            pending={pending}
            onJumpToBlock={(blockId) => {
              const owner = plan.blocks.find((block) => block.id === blockId)
              jumpToStep(owner?.stepId ?? '')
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
