import type { Edge, Node } from '@xyflow/react'

import type { Process, ProcessState } from '@/api/types'
import type { StateCardData } from '@/components/process/StateCard'

const W = 212
const H = 96
const GAP_X = 44
const GAP_Y = 72

/**
 * A lifecycle is read from its start downwards, so depth is distance from the initial state along
 * the transitions that can actually happen. An unwired move is drawn but does not place anything:
 * a state reachable only through one is as far away as it really is, which is never.
 */
export function layout(process: Process): { nodes: Node[]; edges: Edge[] } {
  const rank = ranks(process)
  const rows = new Map<number, ProcessState[]>()
  for (const state of process.states) {
    const r = rank.get(state.key) ?? 0
    rows.set(r, [...(rows.get(r) ?? []), state])
  }

  const placed = new Map<string, { x: number; y: number }>()
  for (const [r, row] of [...rows.entries()].sort((a, b) => a[0] - b[0])) {
    const width = row.length * W + (row.length - 1) * GAP_X
    row.forEach((state, i) => {
      placed.set(state.key, { x: i * (W + GAP_X) - width / 2, y: r * (H + GAP_Y) })
    })
  }

  const stuck = new Set(process.stuck)

  return {
    nodes: process.states.map((state) => ({
      id: state.key,
      type: 'state',
      position: placed.get(state.key) ?? { x: 0, y: 0 },
      data: { state, stuck: stuck.has(state.key) } as unknown as StateCardData,
      draggable: false,
    })),
    edges: process.transitions.map((t, i) => ({
      id: `t${i}`,
      source: t.from,
      target: t.to,
      type: 'smoothstep',
      label: t.trigger,
      className: t.unwired ? 'flow-edge-unwired' : 'flow-edge-call',
      data: { transition: t },
    })),
  }
}

/**
 * Breadth-first from the start over the moves that can happen. Anything only an unwired move
 * could reach is seeded below everything reachable and then walked onwards from there — otherwise
 * a lifecycle whose middle is unwired dumps its entire second half into one row, which is the
 * shape of the bug rather than the shape of the process.
 */
function ranks(process: Process): Map<string, number> {
  const out = new Map<string, number>()
  const start = process.states.find((s) => s.kind === 'initial')
  if (!start) return out

  const next = new Map<string, string[]>()
  for (const t of process.transitions) {
    if (t.unwired) continue
    next.set(t.from, [...(next.get(t.from) ?? []), t.to])
  }

  const walk = (from: string[]) => {
    const queue = [...from]
    while (queue.length) {
      const key = queue.shift() as string
      for (const to of next.get(key) ?? []) {
        if (out.has(to)) continue
        out.set(to, (out.get(key) ?? 0) + 1)
        queue.push(to)
      }
    }
  }

  out.set(start.key, 0)
  walk([start.key])

  // Seed one unreached state at a time and walk on, so its descendants keep their own depth.
  let guard = process.states.length
  while (guard-- > 0) {
    const orphan = process.states.find((s) => !out.has(s.key))
    if (!orphan) break
    out.set(orphan.key, Math.max(0, ...out.values()) + 1)
    walk([orphan.key])
  }
  return out
}
