import { useParams } from 'react-router-dom'
import { toast } from 'sonner'

import { usePlan, useUpdatePlanDetails } from '@/api/queries'
import { ErrorState, Spinner } from '@/components/common/States'
import { ProseField } from '@/components/plan/ProseField'
import { PlanDocProvider } from '@/editor/PlanDocContext'
import { PlanEditor } from '@/editor/PlanEditor'

export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const { data: plan, isPending, error } = usePlan(planId)
  const details = useUpdatePlanDetails(planId)

  if (isPending) return <Spinner label="Loading the plan" />
  if (error) return <ErrorState error={error} />

  const editable = plan.actions.canEditBlocks
  const save = (patch: { title?: string; summary?: string }) =>
    details.mutate(patch, { onError: (e) => toast.error(e instanceof Error ? e.message : 'Could not save') })

  return (
    <div className="h-full overflow-y-auto bg-canvas">
      <article className="mx-auto max-w-doc px-6 pb-32 pt-12" lang={plan.language}>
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
          <PlanDocProvider plan={plan}>
            <PlanEditor key={plan.id} plan={plan} editable={editable} />
          </PlanDocProvider>
        </div>
      </article>
    </div>
  )
}
