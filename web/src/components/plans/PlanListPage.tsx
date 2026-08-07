import { Archive, Inbox, Plug, SquareTerminal, X } from 'lucide-react'
import { useMemo } from 'react'

import { usePlans, useProjects } from '@/api/queries'
import type { PlanListParams } from '@/api/client'
import type { PlanStatus, PlanSummary } from '@/api/types'
import { EmptyState, ErrorState } from '@/components/common/States'
import { PlanFilters } from '@/components/plans/PlanFilters'
import { PlanListSkeleton } from '@/components/plans/PlanListSkeleton'
import { PlanRow } from '@/components/plans/PlanRow'
import { QueueStats } from '@/components/plans/QueueStats'
import { PageHeader } from '@/components/layout/PageHeader'
import { usePlanFilters } from '@/hooks/usePlanFilters'
import { STATUS_META, STATUS_ORDER } from '@/lib/status'

export function PlanListPage() {
  const { statuses, query, archived, project, setStatuses, setQuery, setProject, toggleStatus } =
    usePlanFilters()
  const { data: projects } = useProjects()
  const scope = projects?.find((candidate) => candidate.id === project)

  const params = useMemo<PlanListParams>(
    () => ({
      ...(statuses.length ? { status: statuses } : {}),
      ...(query.trim() ? { q: query.trim() } : {}),
      ...(archived ? { archived: true } : {}),
      ...(project ? { project } : {}),
    }),
    [statuses, query, archived, project],
  )

  const { data: plans, isPending, error } = usePlans(params)
  const { data: allPlans } = usePlans({
    ...(archived ? { archived: true } : {}),
    ...(project ? { project } : {}),
  })

  const counts = useMemo(() => countByStatus(allPlans), [allPlans])
  const grouped = useMemo(() => groupByStatus(plans), [plans])
  const filtered = statuses.length > 0 || query.trim().length > 0

  return (
    <div className="relative flex h-full flex-col">
      <PageHeader crumbs={[{ label: archived ? "Archived" : "Plans" }]} />

      <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="app-glow border-b border-line">
        <div className="mx-auto w-full max-w-5xl px-6 pb-8 pt-12">
          <h1 className="text-2xl font-semibold tracking-tight text-ink">
            {archived ? 'Archived' : 'Plans'}
          </h1>
          <p className="mt-1.5 text-sm text-ink-2">
            {archived
              ? 'Out of circulation and hidden from the agent. Restore one to bring it back, or delete it for good.'
              : 'Review what the agent intends to do before it writes any code.'}
          </p>

          {scope && (
            <button
              type="button"
              onClick={() => setProject('')}
              className="group mt-3 inline-flex items-center gap-1.5 rounded-md border border-line bg-raised px-2 py-1 text-xs text-ink-2 transition-colors hover:border-line-strong hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <Plug className="size-3.5 text-ink-3" aria-hidden />
              {scope.name}
              <X className="size-3.5 text-ink-3 group-hover:text-ink" aria-hidden />
              <span className="sr-only">Show every project</span>
            </button>
          )}
        </div>
      </div>

      <div className="mx-auto w-full max-w-5xl space-y-6 px-6 pb-16 pt-6">
        {!archived && allPlans && allPlans.length > 0 && <QueueStats plans={allPlans} />}

        <PlanFilters
          selected={statuses}
          counts={counts}
          onToggle={toggleStatus}
          onClear={() => setStatuses([])}
          query={query}
          onQueryChange={setQuery}
        />

        {isPending && <PlanListSkeleton />}
        {error && <ErrorState error={error} />}

        {plans && plans.length === 0 && filtered && (
          <EmptyState
            icon={Inbox}
            title="Nothing matches those filters"
            hint="Clear the status chips or the title filter to see the whole queue."
          />
        )}

        {plans && plans.length === 0 && !filtered && (
          <EmptyState
            icon={archived ? Archive : scope ? Plug : SquareTerminal}
            title={
              archived
                ? scope
                  ? `Nothing archived in ${scope.name}`
                  : 'Nothing archived'
                : scope
                  ? `No plans in ${scope.name} yet`
                  : 'No plans yet'
            }
            hint={
              archived
                ? 'Archiving a plan puts it here, out of the list and out of the agent’s reach.'
                : scope
                  ? `You are looking at ${scope.name} only. Clear the project chip above to see every plan.`
                  : 'Plans appear here the moment an agent calls create_plan over MCP.'
            }
          />
        )}

        {grouped.map(([status, group]) => (
          <section key={status} className="space-y-2">
            <div className="flex items-center gap-2 px-0.5">
              <h2 className="text-xs font-medium uppercase tracking-wider text-ink-3">
                {STATUS_META[status].label}
              </h2>
              <span className="tabular text-2xs text-ink-3">{group.length}</span>
              <span className="h-px flex-1 bg-line" aria-hidden />
            </div>

            <div className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface shadow-e1">
              {group.map((plan) => (
                <PlanRow key={plan.id} plan={plan} />
              ))}
            </div>
          </section>
        ))}
      </div>
      </div>
    </div>
  )
}

function countByStatus(plans?: PlanSummary[]): Partial<Record<PlanStatus, number>> {
  const counts: Partial<Record<PlanStatus, number>> = {}
  for (const plan of plans ?? []) {
    counts[plan.status] = (counts[plan.status] ?? 0) + 1
  }
  return counts
}

/** Grouped in review order so what needs a decision sits at the top of the page. */
function groupByStatus(plans?: PlanSummary[]): [PlanStatus, PlanSummary[]][] {
  if (!plans?.length) return []

  return STATUS_ORDER.map(
    (status) => [status, plans.filter((plan) => plan.status === status)] as const,
  ).filter((entry): entry is [PlanStatus, PlanSummary[]] => entry[1].length > 0)
}
