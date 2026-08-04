import { useCallback, useMemo, useState } from 'react'

import type { Plan } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { CommentList } from '@/components/comments/CommentList'
import { PlanOutline, type OutlineEntry } from '@/components/plan/PlanOutline'
import { ModeToggle } from '@/components/plan/ModeToggle'
import { SaveIndicator } from '@/components/plan/SaveIndicator'
import { Button } from '@/components/ui/button'
import { PlanDocProvider } from '@/editor/PlanDocContext'
import { PlanEditor } from '@/editor/PlanEditor'
import { useDocumentSave } from '@/editor/useDocumentSave'
import { useActiveSection } from '@/hooks/useActiveSection'
import { languageOverride } from '@/lib/language'

interface PlanDocumentProps {
  plan: Plan
  pending: boolean
  onComment: (anchor: CommentAnchor) => void
  onAnswer: (blockId: string, answer: string) => void
}

export function PlanDocument({ plan, pending, onComment, onAnswer }: PlanDocumentProps) {
  const [scroller, setScroller] = useState<HTMLDivElement | null>(null)
  // Reading is the default: edit mode shows raw markdown, which is the wrong thing to read.
  const [mode, setMode] = useState<'read' | 'edit'>('read')
  const editable = plan.actions.canEditBlocks && mode === 'edit'
  const { state: saveState, onStructureChange } = useDocumentSave(plan)

  const planComments = plan.comments.filter((comment) => !comment.stepId && !comment.blockId)

  const sectionIds = useMemo(() => plan.steps.map((step) => `step-${step.id}`), [plan.steps])
  const activeId = useActiveSection(sectionIds, scroller)

  const entries = useMemo<OutlineEntry[]>(
    () =>
      plan.steps.map((step, index) => ({
        id: `step-${step.id}`,
        label: step.title,
        ordinal: index + 1,
      })),
    [plan.steps],
  )

  const jumpTo = useCallback((id: string) => {
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, [])

  const jumpToStep = useCallback(
    (stepId: string) => (stepId ? jumpTo(`step-${stepId}`) : scroller?.scrollTo({ top: 0 })),
    [jumpTo, scroller],
  )

  return (
    // relative, or sr-only spans escape the scrollport and make the whole page scroll
    <div ref={setScroller} className="relative h-full overflow-y-auto bg-canvas">
      <div className="mx-auto flex w-full max-w-6xl gap-10 px-6 pb-32 pt-10">
        {/* The gutter reserve sits outside max-w-doc, or the controls would eat the reading measure. */}
        <article
          className="mx-auto w-full min-w-0 max-w-[calc(var(--container-doc)+6rem)] pl-24"
          lang={languageOverride(plan.language)}
        >
          <PlanDocProvider
            plan={plan}
            pending={pending}
            onComment={onComment}
            onAnswer={onAnswer}
            jumpToStep={jumpToStep}
            editable={editable}
          >
            <PlanEditor
              key={editable ? 'edit' : 'read'}
              plan={plan}
              editable={editable}
              onStructureChange={onStructureChange}
            />
          </PlanDocProvider>

          <section className="mt-16 border-t border-line pt-6">
            <div className="flex items-center justify-between">
              <h2 className="text-2xs font-medium uppercase tracking-wider text-ink-3">
                On the plan as a whole
              </h2>
              {plan.actions.canComment && (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => onComment({ kind: 'plan' })}
                  className="h-6 px-1.5 text-2xs text-ink-3 hover:text-ink"
                >
                  Comment
                </Button>
              )}
            </div>
            <CommentList comments={planComments} emptyLabel="No comments yet." />
          </section>
        </article>

        <aside className="hidden w-48 shrink-0 xl:block">
          <div className="sticky top-10 space-y-3">
            {plan.actions.canEditBlocks && (
              <ModeToggle mode={mode} onChange={setMode} />
            )}
            <SaveIndicator state={saveState} />
            <PlanOutline entries={entries} activeId={activeId} onJump={jumpTo} />
          </div>
        </aside>
      </div>
    </div>
  )
}
