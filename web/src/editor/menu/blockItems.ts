import type { BlockType } from '@/api/types'
import { BLOCK_META } from '@/lib/blockMeta'

export interface BlockItem {
  type: BlockType
  label: string
  hint: string
  group: 'Basic' | 'Structure' | 'Reference'
}

/**
 * Derived from BLOCK_META rather than hand-listed, so a new block type gets its slash command for
 * free — the same rule that keeps blockMeta the one place a type is described.
 */
const SHAPE: Record<BlockType, { hint: string; group: BlockItem['group'] }> = {
  note: { hint: 'Plain prose', group: 'Basic' },
  heading: { hint: '##', group: 'Basic' },
  callout: { hint: 'Impossible to miss', group: 'Basic' },
  risk: { hint: 'What could go wrong', group: 'Basic' },
  open_question: { hint: 'Waiting on a decision', group: 'Basic' },
  code: { hint: 'A snippet', group: 'Structure' },
  diff: { hint: 'A unified patch', group: 'Structure' },
  diagram: { hint: 'Mermaid', group: 'Structure' },
  data_model: { hint: 'Fields and relations', group: 'Structure' },
  api_contract: { hint: 'Method and route', group: 'Structure' },
  file_tree: { hint: 'Paths as a tree', group: 'Reference' },
  file_map: { hint: 'Create, modify, delete', group: 'Reference' },
  flow_ref: { hint: 'An entry point', group: 'Reference' },
}

export const BLOCK_ITEMS: BlockItem[] = (Object.keys(SHAPE) as BlockType[]).map((type) => ({
  type,
  label: BLOCK_META[type].label,
  ...SHAPE[type],
}))

export const BLOCK_GROUPS: BlockItem['group'][] = ['Basic', 'Structure', 'Reference']
