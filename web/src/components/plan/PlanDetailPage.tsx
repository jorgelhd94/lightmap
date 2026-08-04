import type { ReactNode } from 'react'
import { useParams } from 'react-router-dom'
import { toast } from 'sonner'

import { isNotFound } from '@/api/client'
import { usePlan, useUpdatePlanDetails } from '@/api/queries'
import { ErrorState, Spinner } from '@/components/common/States'
import { MissingPlan } from '@/components/plan/MissingPlan'
import { ProseField } from '@/components/plan/ProseField'
import { PlanEditor } from '@/editor/PlanEditor'

/** Every state of this page sits in the same reading column, so none of them is full-bleed. */
function PlanFrame({ children, lang }: { children: ReactNode; lang?: string }) {
  return (
    <div className="h-full overflow-y-auto bg-canvas">
      <article className="mx-auto max-w-doc px-6 pb-32 pt-12" lang={lang}>
        {children}
      </article>
    </div>
  )
}

export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const { data: plan, isPending, error } = usePlan(planId)
  const details = useUpdatePlanDetails(planId)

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

  const editable = plan.actions.canEditBlocks
  const save = (patch: { title?: string; summary?: string }) =>
    details.mutate(patch, { onError: (e) => toast.error(e instanceof Error ? e.message : 'Could not save') })

  return (
    <PlanFrame lang={plan.language}>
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

      <div className="mt-10">
        <PlanEditor key={plan.id} plan={plan} editable={editable} />
      </div>
    </PlanFrame>
  )
}
