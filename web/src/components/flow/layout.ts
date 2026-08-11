import type { Edge, Node } from '@xyflow/react'

import type { Flow } from '@/api/types'
import { place } from '@/components/flow/dagre'
import type { FlowNodeData } from '@/components/flow/FlowNodeCard'

const W = 268
const H = 112

/**
 * Placement is dagre's, for the same reason the lifecycle's is: a flow with two decisions has
 * edges that skip a rank, and ordering nodes within a rank so those do not cross is the part a
 * depth count never did.
 */
export function layout(flow: Flow): { nodes: Node[]; edges: Edge[] } {
  const byID = new Map(flow.nodes.map((n) => [n.id, n]))
  const dead = deadEnds(flow)

  const at = place(
    flow.nodes.map((n) => ({ id: n.id, width: W, height: H })),
    flow.edges.map((e) => ({ from: e.from, to: e.to, label: e.label })),
    { rankSep: 74, nodeSep: 44 },
  )

  return {
    nodes: flow.nodes.map((node) => ({
      id: node.id,
      type: 'crossing',
      position: at.get(node.id) ?? { x: 0, y: 0 },
      data: { node, terminal: dead.has(node.id) } as unknown as FlowNodeData,
      draggable: false,
    })),
    edges: flow.edges.map((edge, i) => ({
      id: `e${i}`,
      source: edge.from,
      target: edge.to,
      // Orthogonal, not bezier: a curve in a top-down graph swings out across its neighbours and
      // back, and two of them crossing is unreadable at the moment a reader follows a branch.
      type: 'labelled',
      label: edge.label || undefined,
      // Nothing calls across a queue, so the hop cannot be drawn like a call without lying.
      animated: edge.kind === 'queue',
      className: edgeClass(edge.kind, dead.has(edge.to)),
    })),
  }
  // byID is what deadEnds needs; keeping it here keeps the walk to one pass over the nodes.
  function edgeClass(kind: string, intoDeadEnd: boolean): string {
    if (kind === 'queue') return 'flow-edge-queue'
    // The branch that stops is drawn quieter than the one the flow carries on down.
    return intoDeadEnd && byID.size > 0 ? 'flow-edge-aside' : 'flow-edge-call'
  }
}

/**
 * Where the flow stops early. An exit with nothing after it is the end of a branch, and telling
 * those apart from the spine is what keeps a decision from reading as two equal continuations.
 */
function deadEnds(flow: Flow): Set<string> {
  const outgoing = new Set(flow.edges.map((e) => e.from))
  const last = flow.nodes.filter((n) => !outgoing.has(n.id))
  if (last.length < 2) return new Set()

  const depth = depths(flow)
  const deepest = Math.max(...last.map((n) => depth.get(n.id) ?? 0))
  return new Set(last.filter((n) => (depth.get(n.id) ?? 0) < deepest).map((n) => n.id))
}

/** The longest path in, which is only used to tell a stopped branch from the one that carries on. */
function depths(flow: Flow): Map<string, number> {
  const incoming = new Map<string, string[]>()
  for (const node of flow.nodes) incoming.set(node.id, [])
  for (const edge of flow.edges) incoming.get(edge.to)?.push(edge.from)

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
