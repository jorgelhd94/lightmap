import type { BlockType, PlanBlock } from '@/api/types'

export interface PlanSection {
  id: string
  label: string
  blocks: PlanBlock[]
}

// Plan-level blocks are shared reference, so they read as a document rather than one long column.
const GROUPS: { id: string; label: string; types: BlockType[] }[] = [
  { id: 'decisions', label: 'Decisions', types: ['open_question'] },
  { id: 'context', label: 'Context', types: ['callout', 'note', 'risk'] },
  { id: 'architecture', label: 'Architecture', types: ['diagram', 'flow_ref'] },
  { id: 'data-model', label: 'Data model', types: ['data_model'] },
  { id: 'api', label: 'API', types: ['api_contract'] },
  { id: 'files', label: 'Files', types: ['file_tree', 'file_map'] },
  { id: 'reference', label: 'Reference', types: ['code', 'diff'] },
]

const GROUP_OF = new Map<BlockType, string>(
  GROUPS.flatMap((group) => group.types.map((type) => [type, group.id] as const)),
)

/** Ordered by first appearance so the author's sequence survives the grouping. */
export function planSections(blocks: PlanBlock[]): PlanSection[] {
  const byGroup = new Map<string, PlanBlock[]>()

  for (const block of blocks) {
    const id = GROUP_OF.get(block.type) ?? 'context'
    byGroup.set(id, [...(byGroup.get(id) ?? []), block])
  }

  return [...byGroup].map(([id, grouped]) => ({
    id: `section-${id}`,
    label: GROUPS.find((group) => group.id === id)?.label ?? 'Context',
    blocks: grouped,
  }))
}
