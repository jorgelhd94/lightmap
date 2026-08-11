import type { Edge, Node } from '@xyflow/react'

import type { Process } from '@/api/types'
import { place } from '@/components/flow/dagre'
import type { StateCardData } from '@/components/process/StateCard'

const W = 212
const H = 96

/**
 * A state machine is not a tree. It has edges that skip ranks and edges that go back up, and
 * ordering the states within a rank so those do not cross is the work — which is dagre's, not
 * ours. Counting depth by hand put Failed beside Validating and left two labels on the same spot.
 */
export function layout(process: Process): { nodes: Node[]; edges: Edge[] } {
  const at = place(
    process.states.map((s) => ({ id: s.key, width: W, height: H })),
    process.transitions.map((t) => ({ from: t.from, to: t.to, label: shortTrigger(t.trigger) })),
    { rankSep: 128, nodeSep: 76 },
  )

  const stuck = new Set(process.stuck)

  return {
    nodes: process.states.map((state) => ({
      id: state.key,
      type: 'state',
      position: at.get(state.key) ?? { x: 0, y: 0 },
      data: { state, stuck: stuck.has(state.key) } as unknown as StateCardData,
      draggable: false,
    })),
    edges: process.transitions.map((t, i) => ({
      id: `t${i}`,
      source: t.from,
      target: t.to,
      // A state that loops back to itself needs a curve; an orthogonal run would leave and
      // re-enter at the same point and draw nothing at all.
      type: t.from === t.to ? 'default' : 'labelled',
      // The whole trigger is thirty-odd characters of prefix every transition shares. What tells
      // one from another is its last segment, and the full string is one click away in the panel.
      label: shortTrigger(t.trigger),
      className: t.unwired ? 'flow-edge-unwired' : 'flow-edge-call',
      data: { transition: t },
    })),
  }
}

/** ledger:bankpayoutleg:validationapproved reads as validationapproved, the part that differs. */
export function shortTrigger(trigger: string): string {
  const parts = trigger.split(':')
  const last = parts[parts.length - 1] ?? trigger
  // A route or a sentence has no colon worth cutting on, and shortening it would say less.
  return parts.length > 1 && last.length > 2 ? last : trigger
}
