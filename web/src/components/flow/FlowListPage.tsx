import { Route, Waypoints } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useFlows } from '@/api/queries'
import { EmptyState, ErrorState } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { relativeTime } from '@/lib/time'

/** The picker. Not a map you read — the way you choose which process to open. */
export function FlowListPage() {
  const project = useCurrentProject()
  const { data: flows, isPending, error } = useFlows(project)

  return (
    <div className="flex h-full flex-col">
      <PageHeader crumbs={[{ label: 'Flows' }]} />

      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-5xl space-y-4 px-6 pb-16 pt-6">
          {error && <ErrorState error={error} />}

          {!isPending && flows && flows.length === 0 && (
            <EmptyState
              icon={Waypoints}
              title="No flows traced yet"
              hint="An agent traces one with create_flow over MCP — a process end to end, with a citation under every step."
            />
          )}

          {flows && flows.length > 0 && (
            <div className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface shadow-e1">
              {flows.map((flow) => (
                <Link
                  key={flow.id}
                  to={`/flows/${flow.id}`}
                  className="group flex items-center gap-4 px-4 py-3 transition-colors hover:bg-raised/45"
                >
                  <Waypoints className="size-4 shrink-0 text-flow" aria-hidden />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-medium text-ink group-hover:text-white">
                      {flow.name}
                    </span>
                    <span className="mt-0.5 flex items-center gap-1.5 truncate font-mono text-2xs text-ink-3">
                      <Route className="size-3" aria-hidden />
                      {flow.entry}
                    </span>
                  </span>
                  <span className="shrink-0 text-2xs text-ink-3">{flow.nodeCount} steps</span>
                  <span className="hidden shrink-0 text-2xs text-ink-3 sm:inline">
                    {relativeTime(flow.updatedAt)}
                  </span>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
