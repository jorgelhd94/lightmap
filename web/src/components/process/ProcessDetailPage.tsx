import {
  Background,
  BackgroundVariant,
  Controls,
  PanOnScrollMode,
  ReactFlow,
  type Edge,
  type Node,
} from '@xyflow/react'
import { GitCommitHorizontal, TriangleAlert, Unplug, Waypoints } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useParams } from 'react-router-dom'

import '@xyflow/react/dist/base.css'

import { useProcess } from '@/api/queries'
import { Missing } from '@/components/common/Missing'
import { WhatChanged } from '@/components/common/WhatChanged'
import { Spinner } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { useAdoptProject } from '@/hooks/useAdoptProject'
import { LabelledEdge } from '@/components/flow/LabelledEdge'
import { StateCard } from '@/components/process/StateCard'
import { layout } from '@/components/process/layout'
import { TransitionPanel } from '@/components/process/TransitionPanel'

const nodeTypes = { state: StateCard }
const edgeTypes = { labelled: LabelledEdge }

export function ProcessDetailPage() {
  const { processId = '' } = useParams()
  const { data: process, isPending, error } = useProcess(processId)
  const [selected, setSelected] = useState<string | null>(null)
  useAdoptProject(process?.projectId)

  const placed = useMemo(() => (process ? layout(process) : { nodes: [], edges: [] }), [process])
  const decorated = useMemo<Node[]>(
    () =>
      placed.nodes.map((node) => ({
        ...node,
        selected: node.id === selected,
        data: { ...node.data, onPick: (key: string) => setSelected(key || null) },
      })),
    [placed.nodes, selected],
  )

  if (isPending) return <Spinner label="Loading lifecycle" />
  if (error) return <Missing kind="lifecycle" error={error} />
  if (!process) return null

  const leaving = process.transitions.filter((t) => t.from === selected)
  const unwired = process.transitions.filter((t) => t.unwired)

  return (
    <div className="flex h-full flex-col">
      <PageHeader crumbs={[{ label: 'Flows', to: '/flows' }, { label: process.name }]} />

      <div className="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1.5 border-b border-line px-6 py-3">
        <h1 className="text-sm font-semibold text-ink">{process.name}</h1>
        <span className="font-mono text-2xs text-ink-2">{process.entity}</span>
        {process.commit && (
          <span className="inline-flex items-center gap-1 font-mono text-2xs text-ink-3">
            <GitCommitHorizontal className="size-3.5" aria-hidden />
            {process.commit.slice(0, 7)}
          </span>
        )}
        <span className="ml-auto text-2xs text-ink-3">{process.states.length} states</span>
      </div>

      {/* The two answers no chain of flows gives, stated before the drawing rather than found in it. */}
      {(process.stuck.length > 0 || unwired.length > 0) && (
        <div className="flex shrink-0 flex-wrap gap-x-6 gap-y-1 border-b border-line bg-danger-soft px-6 py-2 text-2xs">
          {process.stuck.length > 0 && (
            <span className="inline-flex items-center gap-1.5 text-danger">
              <TriangleAlert className="size-3.5" aria-hidden />
              Nothing leaves {process.stuck.join(', ')}, and none of them is an ending
            </span>
          )}
          {unwired.length > 0 && (
            <span className="inline-flex items-center gap-1.5 text-ink-2">
              <Unplug className="size-3.5 text-danger" aria-hidden />
              {unwired.length} move{unwired.length === 1 ? '' : 's'} nothing emits
            </span>
          )}
        </div>
      )}

      <WhatChanged changes={process.changes} />

      <div className="relative min-h-0 flex-1">
        <ReactFlow
          nodes={decorated}
          edges={placed.edges as Edge[]}
          nodeTypes={nodeTypes}
          edgeTypes={edgeTypes}
          fitView
          fitViewOptions={{ padding: 0.3, minZoom: 0.7, maxZoom: 1 }}
          minZoom={0.25}
          maxZoom={1.6}
          zoomOnScroll={false}
          panOnScroll
          panOnScrollMode={PanOnScrollMode.Free}
          zoomOnPinch
          proOptions={{ hideAttribution: true }}
          onPaneClick={() => setSelected(null)}
          className="bg-canvas"
        >
          <Background variant={BackgroundVariant.Dots} gap={22} size={1} className="text-line" />
          <Controls showInteractive={false} className="flow-controls" />
        </ReactFlow>

        {selected && leaving.length > 0 && (
          <TransitionPanel
            state={process.states.find((s) => s.key === selected)?.name ?? selected}
            transitions={leaving}
            states={process.states}
            onClose={() => setSelected(null)}
          />
        )}
      </div>

      {process.summary && (
        <p className="flex shrink-0 items-start gap-2 border-t border-line bg-sunken px-6 py-2.5 text-2xs text-ink-2">
          <Waypoints className="mt-px size-3.5 shrink-0 text-flow" aria-hidden />
          <span>{process.summary}</span>
        </p>
      )}
    </div>
  )
}
