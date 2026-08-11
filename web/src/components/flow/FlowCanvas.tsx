import {
  Background,
  BackgroundVariant,
  Controls,
  PanOnScrollMode,
  ReactFlow,
  useEdgesState,
  useNodesState,
  type Edge,
  type Node,
} from '@xyflow/react'
import { useEffect, useMemo } from 'react'

import '@xyflow/react/dist/base.css'

import type { Flow } from '@/api/types'
import { FlowNodeCard } from '@/components/flow/FlowNodeCard'
import { LabelledEdge } from '@/components/flow/LabelledEdge'
import { layout } from '@/components/flow/layout'

const nodeTypes = { crossing: FlowNodeCard }
const edgeTypes = { labelled: LabelledEdge }

interface FlowCanvasProps {
  flow: Flow
  selected: string | null
  onPick: (id: string) => void
}

export function FlowCanvas({ flow, selected, onPick }: FlowCanvasProps) {
  const placed = useMemo(() => layout(flow), [flow])
  const [nodes, setNodes, onNodesChange] = useNodesState<Node>(placed.nodes)
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>(placed.edges)

  useEffect(() => {
    setNodes(placed.nodes)
    setEdges(placed.edges)
  }, [placed, setNodes, setEdges])

  // Selection dims the rest rather than hiding it: a flow is about where a step sits in the whole.
  const decorated = useMemo(
    () =>
      nodes.map((node) => ({
        ...node,
        selected: node.id === selected,
        data: { ...node.data, dimmed: selected !== null && node.id !== selected, onPick },
      })),
    [nodes, selected, onPick],
  )

  return (
    <ReactFlow
      nodes={decorated}
      edges={edges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      nodeTypes={nodeTypes}
      edgeTypes={edgeTypes}
      fitView
      // Legible first: fitView on its own shrinks a seventeen-node flow until no label can be
      // read, and a drawing you have to zoom into before it says anything is a worse table.
      fitViewOptions={{ padding: 0.3, minZoom: 0.75, maxZoom: 1 }}
      minZoom={0.25}
      maxZoom={1.6}
      // Scroll moves the flow, it does not resize it. A canvas that zooms on every wheel tick
      // fights the one gesture a reader uses constantly, which is following the thing downwards.
      zoomOnScroll={false}
      panOnScroll
      panOnScrollMode={PanOnScrollMode.Free}
      // Ctrl and the wheel is the pinch gesture the browser already reports, so zoom keeps a way in.
      zoomOnPinch
      proOptions={{ hideAttribution: true }}
      onPaneClick={() => onPick('')}
      className="bg-canvas"
    >
      <Background variant={BackgroundVariant.Dots} gap={22} size={1} className="text-line" />
      <Controls showInteractive={false} className="flow-controls" />
    </ReactFlow>
  )
}
