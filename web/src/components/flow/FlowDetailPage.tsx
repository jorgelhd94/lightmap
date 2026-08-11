import { CircleAlert, GitCommitHorizontal, Route } from 'lucide-react'
import { useState } from 'react'
import { useParams } from 'react-router-dom'

import { useFlow } from '@/api/queries'
import { Missing } from '@/components/common/Missing'
import { WhatChanged } from '@/components/common/WhatChanged'
import { Spinner } from '@/components/common/States'
import { FlowCanvas } from '@/components/flow/FlowCanvas'
import { FlowNodePanel } from '@/components/flow/FlowNodePanel'
import { PageHeader } from '@/components/layout/PageHeader'
import { useAdoptProject } from '@/hooks/useAdoptProject'

export function FlowDetailPage() {
  const { flowId = '' } = useParams()
  const { data: flow, isPending, error } = useFlow(flowId)
  const [selected, setSelected] = useState<string | null>(null)
  useAdoptProject(flow?.projectId)

  if (isPending) return <Spinner label="Loading flow" />
  if (error) return <Missing kind="flow" error={error} />
  if (!flow) return null

  const node = flow.nodes.find((n) => n.id === selected) ?? null

  return (
    <div className="flex h-full flex-col">
      <PageHeader crumbs={[{ label: 'Flows', to: '/flows' }, { label: flow.name }]} />

      <div className="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1.5 border-b border-line px-6 py-3">
        <h1 className="text-sm font-semibold text-ink">{flow.name}</h1>
        <span className="inline-flex items-center gap-1.5 font-mono text-2xs text-ink-2">
          <Route className="size-3.5 text-ink-3" aria-hidden />
          {flow.entry}
        </span>
        {flow.crosses.length > 1 && (
          <span className="text-2xs text-ink-3">{flow.crosses.join(' → ')}</span>
        )}
        {flow.commit && (
          <span className="inline-flex items-center gap-1 font-mono text-2xs text-ink-3">
            <GitCommitHorizontal className="size-3.5" aria-hidden />
            {flow.commit.slice(0, 7)}
          </span>
        )}
        <span className="ml-auto text-2xs text-ink-3">{flow.nodes.length} steps</span>
      </div>

      <WhatChanged changes={flow.changes} />

      <div className="relative min-h-0 flex-1">
        <FlowCanvas flow={flow} selected={selected} onPick={(id) => setSelected(id || null)} />
        {node && <FlowNodePanel node={node} onClose={() => setSelected(null)} />}
      </div>

      {/* What the trace did not follow gets its own strip rather than floating over the drawing:
          it is always true of the flow, and a bar that covers the last row is worse than a tab. */}
      <p className="flex shrink-0 items-start gap-2 border-t border-line bg-sunken px-6 py-2.5 text-2xs text-ink-2">
        <CircleAlert className="mt-px size-3.5 shrink-0 text-question" aria-hidden />
        <span>
          <span className="font-medium text-ink">No seguido:</span> {flow.gaps}
        </span>
      </p>
    </div>
  )
}
