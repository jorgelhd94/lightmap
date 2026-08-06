import type { ReactNode } from 'react'
import { useParams } from 'react-router-dom'
import { toast } from 'sonner'

import { isNotFound } from '@/api/client'
import { usePlan, useUpdatePlanDetails } from '@/api/queries'
import type { Plan } from '@/api/types'
import { ErrorState, Spinner } from '@/components/common/States'
import { BackToPlans } from '@/components/plan/BackToPlans'
import { MissingPlan } from '@/components/plan/MissingPlan'
import { PlanOutline } from '@/components/plan/PlanOutline'
import { PlanToolbar } from '@/components/plan/PlanToolbar'
import { ProseField } from '@/components/plan/ProseField'
import { PlanEditor, usePlanEditor } from '@/editor/PlanEditor'

interface PlanFrameProps {
  children: ReactNode
  aside?: ReactNode
  toolbar?: ReactNode
  lang?: string
}

/**
 * Every state of this page sits in the same reading column, so none of them is full-bleed. The
 * column keeps its measure whatever the viewport does; the aside takes the space beside it and
 * takes none at all when it has nothing to show.
 */
function PlanFrame({ children, aside, toolbar, lang }: PlanFrameProps) {
  return (
    <div className="h-full overflow-y-auto bg-canvas">
      {/* No fill: the row belongs to the page, not to a chrome bar. The outline starts below it
          so the review controls at its right always have the corner to themselves. */}
      <header className="flex h-14 items-center justify-between gap-4 px-6">
        <BackToPlans />
        {toolbar}
      </header>

      <div className="flex w-full justify-center gap-10 px-6">
        <article className="w-full min-w-0 max-w-doc pb-32 pt-4" lang={lang}>
          {children}
        </article>
        {aside}
      </div>
    </div>
  )
}

export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const { data: plan, isPending, error } = usePlan(planId)

  if (isPending) {
    return (
      <PlanFrame>
        <Spinner label="Loading the plan" />
      </PlanFrame>
    )
  }
  if (error) {
    return <PlanFrame>{isNotFound(error) ? <MissingPlan /> : <ErrorState error={error} />}</PlanFrame>
  }

  // Keyed on the plan so switching plans builds a new editor rather than re-feeding the old one.
  return <PlanView key={plan.id} plan={plan} />
}

function PlanView({ plan }: { plan: Plan }) {
  const details = useUpdatePlanDetails(plan.id)
  const editable = plan.actions.canEditBlocks
  const { editor, menu } = usePlanEditor(plan, editable)

  const save = (patch: { title?: string; summary?: string }) =>
    details.mutate(patch, { onError: (e) => toast.error(e instanceof Error ? e.message : 'Could not save') })

  return (
    <PlanFrame
      lang={plan.language}
      toolbar={<PlanToolbar plan={plan} />}
      aside={editor && <PlanOutline editor={editor} />}
    >
      <ProseField
        value={plan.title}
        editable={editable}
        placeholder="Untitled plan"
        maxLength={200}
        className="text-[1.875rem] font-semibold leading-[1.2] tracking-[-0.021em] text-ink"
        onSave={(title) => title && save({ title })}
      />
      <ProseField
        value={plan.summary}
        editable={editable}
        placeholder="The problem and the outcome, in two or three sentences"
        maxLength={500}
        className="mt-3 text-[1.0625rem] leading-[1.7] text-ink-2"
        onSave={(summary) => save({ summary })}
      />

      <hr className="my-8 border-line" />

      <PlanEditor editor={editor} menu={menu} editable={editable} />
    </PlanFrame>
  )
}
