import dagre from 'dagre'

import type { PlanStep } from '../api/types'

export const NODE_WIDTH = 208
export const NODE_HEIGHT = 56

export interface GraphNode {
  step: PlanStep
  x: number
  y: number
}

export interface GraphEdge {
  id: string
  points: { x: number; y: number }[]
  from: string
  to: string
}

export interface StepGraphLayout {
  nodes: GraphNode[]
  edges: GraphEdge[]
  width: number
  height: number
}

// dagre gives a layered layout that is stable across reloads; a force-directed
// graph would look different every time the same plan is opened.
export function layoutStepGraph(steps: PlanStep[]): StepGraphLayout {
  const graph = new dagre.graphlib.Graph()
  graph.setGraph({ rankdir: 'LR', nodesep: 18, ranksep: 52, marginx: 8, marginy: 8 })
  graph.setDefaultEdgeLabel(() => ({}))

  const known = new Set(steps.map((step) => step.id))
  for (const step of steps) {
    graph.setNode(step.id, { width: NODE_WIDTH, height: NODE_HEIGHT })
  }
  for (const step of steps) {
    for (const parent of step.parentIds) {
      if (known.has(parent)) graph.setEdge(parent, step.id)
    }
  }

  dagre.layout(graph)

  const nodes: GraphNode[] = []
  for (const step of steps) {
    const node = graph.node(step.id)
    if (!node) continue
    nodes.push({ step, x: node.x - NODE_WIDTH / 2, y: node.y - NODE_HEIGHT / 2 })
  }

  const edges: GraphEdge[] = graph.edges().map((edge) => ({
    id: `${edge.v}->${edge.w}`,
    from: edge.v,
    to: edge.w,
    points: graph.edge(edge).points ?? [],
  }))

  const { width, height } = graph.graph()
  return { nodes, edges, width: width ?? NODE_WIDTH, height: height ?? NODE_HEIGHT }
}

export function edgePath(points: { x: number; y: number }[]): string {
  const [first, ...rest] = points
  if (!first) return ''
  return rest.reduce((path, point) => `${path} L ${point.x} ${point.y}`, `M ${first.x} ${first.y}`)
}
