import { useParams } from 'react-router-dom'

import { usePlan } from '@/api/queries'
import { ErrorState, Spinner } from '@/components/common/States'

/**
 * The mounting point for the plan document, deliberately empty. The previous editor was deleted
 * because it grew three editing mechanisms that contradicted each other; see idea.md §10.1 for
 * the three references to study before choosing what replaces it.
 */
export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const { data: plan, isPending, error } = usePlan(planId)

  if (isPending) return <Spinner label="Loading the plan" />
  if (error) return <ErrorState error={error} />

  return (
    <div className="mx-auto max-w-2xl px-6 py-16">
      <h1 className="text-2xl font-semibold tracking-tight text-ink">{plan.title}</h1>
      <p className="mt-2 text-sm text-ink-3">
        {plan.steps.length} steps · {plan.blocks.length} blocks · revision {plan.revision}
      </p>
      <p className="mt-8 rounded-md border border-line bg-surface px-4 py-3 text-sm text-ink-2">
        The plan document is being rebuilt. The API below it is unchanged.
      </p>
    </div>
  )
}
