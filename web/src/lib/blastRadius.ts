import type { Plan } from '@/api/types'

export interface BlastRadius {
  total: number
  create: number
  modify: number
  delete: number
}

/** What the plan says it will touch, counted from file_map rather than from its prose. */
export function blastRadius(plan: Plan): BlastRadius {
  const seen = { create: new Set<string>(), modify: new Set<string>(), delete: new Set<string>() }

  for (const block of plan.blocks) {
    if (block.type !== 'file_map') continue
    for (const key of ['create', 'modify', 'delete'] as const) {
      for (const path of block.payload[key] ?? []) seen[key].add(path)
    }
  }

  const every = new Set([...seen.create, ...seen.modify, ...seen.delete])
  return {
    total: every.size,
    create: seen.create.size,
    modify: seen.modify.size,
    delete: seen.delete.size,
  }
}
