import {
  Background,
  BackgroundVariant,
  Controls,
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
import { layout } from '@/components/flow/layout'

const nodeTypes = { crossing: FlowNodeCard }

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
      fitView
      fitViewOptions={{ padding: 0.18, maxZoom: 1 }}
      minZoom={0.25}
      maxZoom={1.6}
      proOptions={{ hideAttribution: true }}
      onPaneClick={() => onPick('')}
      className="bg-canvas"
    >
      <Background variant={BackgroundVariant.Dots} gap={22} size={1} className="text-line" />
      <Controls showInteractive={false} className="flow-controls" />
    </ReactFlow>
  )
}
