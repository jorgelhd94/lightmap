import dagre from '@dagrejs/dagre'
import type { Edge, Node } from '@xyflow/react'

export interface Sized {
  id: string
  width: number
  height: number
}

export interface Link {
  from: string
  to: string
  /** Reserved space for the label, so two of them never land on the same spot. */
  label?: string
}

/**
 * Placement, by dagre.
 *
 * The first version counted depth by hand, which held for a flow — a shallow DAG of a dozen nodes
 * read top to bottom. It did not hold for a lifecycle: a state machine has cross edges and edges
 * that go back up, and ordering nodes within a rank to keep those from crossing is the part that
 * was never written. Labels landing on top of each other was the same gap, since nothing was
 * reserving room for them.
 */
export function place(
  nodes: Sized[],
  links: Link[],
  options: { rankSep?: number; nodeSep?: number } = {},
): Map<string, { x: number; y: number }> {
  const g = new dagre.graphlib.Graph({ multigraph: true })
  g.setGraph({
    rankdir: 'TB',
    ranksep: options.rankSep ?? 78,
    nodesep: options.nodeSep ?? 56,
    // Dagre's own ordering pass is the whole reason for bringing it in: it is what stops two
    // arrows from crossing where a reader is trying to follow one of them.
    ranker: 'tight-tree',
  })
  g.setDefaultEdgeLabel(() => ({}))

  for (const n of nodes) {
    g.setNode(n.id, { width: n.width, height: n.height })
  }
  links.forEach((link, i) => {
    // A self-loop has no rank to compute and dagre refuses to route one, so it is left out of the
    // layout and drawn as a curve on the node itself.
    if (link.from === link.to) return
    g.setEdge(
      link.from,
      link.to,
      link.label ? { width: label(link.label), height: 18, labelpos: 'c' } : {},
      String(i),
    )
  })

  dagre.layout(g)

  const out = new Map<string, { x: number; y: number }>()
  for (const n of nodes) {
    const placed = g.node(n.id)
    if (!placed) continue
    // dagre centres a node; React Flow positions by its top-left corner.
    out.set(n.id, { x: placed.x - n.width / 2, y: placed.y - n.height / 2 })
  }
  return out
}

// Roughly what the label takes at 11px monospace, which is enough for dagre to keep them apart.
const label = (text: string) => Math.min(text.length * 6.6 + 10, 220)

/** Applies the placement, leaving everything else about the node untouched. */
export function positioned(nodes: Node[], at: Map<string, { x: number; y: number }>): Node[] {
  return nodes.map((node) => ({ ...node, position: at.get(node.id) ?? node.position }))
}

export type { Edge }
