import type { Edge, Node } from '@xyflow/react'

import type { Flow, FlowNode } from '@/api/types'
import type { FlowNodeData } from '@/components/flow/FlowNodeCard'

const NODE_W = 268
const NODE_H = 108
const GAP_X = 64
const GAP_Y = 56

/**
 * A flow is read top to bottom, and a branch is what makes it wide rather than long. Depth comes
 * from the longest path in, so a node always sits below everything that can reach it, and siblings
 * spread sideways around their parent.
 *
 * Deliberately not a general graph layout: a traced flow is a shallow DAG of a dozen nodes, and
 * dagre would bring a dependency to place them worse than counting depth does.
 */
export function layout(flow: Flow): { nodes: Node[]; edges: Edge[] } {
  const depth = depths(flow)
  const rows = new Map<number, FlowNode[]>()

  for (const node of flow.nodes) {
    const d = depth.get(node.id) ?? 0
    rows.set(d, [...(rows.get(d) ?? []), node])
  }

  const placed = new Map<string, { x: number; y: number }>()
  for (const [d, row] of [...rows.entries()].sort((a, b) => a[0] - b[0])) {
    const width = row.length * NODE_W + (row.length - 1) * GAP_X
    row.forEach((node, i) => {
      placed.set(node.id, {
        x: i * (NODE_W + GAP_X) - width / 2,
        y: d * (NODE_H + GAP_Y),
      })
    })
  }

  return {
    nodes: flow.nodes.map((node) => ({
      id: node.id,
      type: 'crossing',
      position: placed.get(node.id) ?? { x: 0, y: 0 },
      data: { node } as unknown as FlowNodeData,
      draggable: false,
    })),
    edges: flow.edges.map((edge, i) => ({
      id: `e${i}`,
      source: edge.from,
      target: edge.to,
      label: edge.label || undefined,
      // Nothing calls across a queue, so the hop cannot be drawn like a call without lying.
      animated: edge.kind === 'queue',
      className: edge.kind === 'queue' ? 'flow-edge-queue' : 'flow-edge-call',
    })),
  }
}

/** The longest path in, so a node never sits above something that reaches it. */
function depths(flow: Flow): Map<string, number> {
  const incoming = new Map<string, string[]>()
  for (const node of flow.nodes) incoming.set(node.id, [])
  for (const edge of flow.edges) {
    incoming.get(edge.to)?.push(edge.from)
  }

  const depth = new Map<string, number>()
  const resolving = new Set<string>()

  const of = (id: string): number => {
    const known = depth.get(id)
    if (known !== undefined) return known
    // A cycle would otherwise recurse forever; a retry loop is a real shape in a traced flow.
    if (resolving.has(id)) return 0
    resolving.add(id)

    const parents = incoming.get(id) ?? []
    const d = parents.length === 0 ? 0 : Math.max(...parents.map(of)) + 1
    resolving.delete(id)
    depth.set(id, d)
    return d
  }

  for (const node of flow.nodes) of(node.id)
  return depth
}
