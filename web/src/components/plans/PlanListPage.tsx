import { Archive, Inbox, SquareTerminal } from 'lucide-react'
import { useMemo } from 'react'

import { usePlanCounts, usePlans, useProjects } from '@/api/queries'
import { PLANS_PER_PAGE, type PlanListParams } from '@/api/client'
import type { PlanStatus, PlanSummary } from '@/api/types'
import { EmptyState, ErrorState } from '@/components/common/States'
import { PlanFilters } from '@/components/plans/PlanFilters'
import { PlanListSkeleton } from '@/components/plans/PlanListSkeleton'
import { PlanRow } from '@/components/plans/PlanRow'
import { QueueStats } from '@/components/plans/QueueStats'
import { PageHeader } from '@/components/layout/PageHeader'
import { Button } from '@/components/ui/button'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { usePlanFilters } from '@/hooks/usePlanFilters'
import { STATUS_META, STATUS_ORDER } from '@/lib/status'

export function PlanListPage() {
  const { statuses, query, archived, setStatuses, setQuery, toggleStatus } = usePlanFilters()
  const project = useCurrentProject()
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

  const { plans, total, isPending, error, hasNextPage, isFetchingNextPage, fetchNextPage } =
    usePlans(params)
  const { data: queue } = usePlanCounts(project)

  const counts = queue?.byStatus ?? {}
  const grouped = useMemo(() => groupByStatus(plans), [plans])
  const filtered = statuses.length > 0 || query.trim().length > 0

  return (
    <div className="relative flex h-full flex-col">
      <PageHeader crumbs={[{ label: archived ? "Archived" : "Plans" }]} />

      <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="mx-auto w-full max-w-5xl space-y-6 px-6 pb-16 pt-6">
        {!archived && queue && <QueueStats counts={queue} />}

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
            icon={archived ? Archive : SquareTerminal}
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
                : 'Plans appear here the moment an agent calls create_plan over MCP.'
            }
          />
        )}

        {plans && plans.length > 0 && (
          <p className="px-0.5 text-2xs text-ink-3">
            {plans.length === total
              ? `${total} plan${total === 1 ? '' : 's'}`
              : `Showing ${plans.length} of ${total}`}
          </p>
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
        {hasNextPage && (
          <div className="flex justify-center pt-2">
            <Button variant="outline" onClick={() => void fetchNextPage()} disabled={isFetchingNextPage}>
              {isFetchingNextPage ? 'Loading…' : `Load ${Math.min(PLANS_PER_PAGE, total - (plans?.length ?? 0))} more`}
            </Button>
          </div>
        )}
      </div>
      </div>
    </div>
  )
}


/** Grouped in review order so what needs a decision sits at the top of the page. */
function groupByStatus(plans?: PlanSummary[]): [PlanStatus, PlanSummary[]][] {
  if (!plans?.length) return []

  return STATUS_ORDER.map(
    (status) => [status, plans.filter((plan) => plan.status === status)] as const,
  ).filter((entry): entry is [PlanStatus, PlanSummary[]] => entry[1].length > 0)
}
