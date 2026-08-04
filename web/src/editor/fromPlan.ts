import type { JSONContent } from '@tiptap/core'

import type { BlockType, Plan, PlanBlock } from '@/api/types'
import { markdownToInline } from '@/editor/markdown'

/** The kinds whose payload is one text field, and which therefore become real text in edit mode. */
export const PROSE_KINDS: BlockType[] = ['note', 'heading', 'callout', 'risk']

/**
 * A plan becomes one flat list of nodes: plan-level blocks, then each step followed by its own.
 * Ownership is position, which is the same rule the server applies when it reads the document
 * back, so the two cannot drift.
 */
export function documentOf(plan: Plan, editable: boolean): JSONContent {
  const content: JSONContent[] = [
    { type: 'planTitle' },
    { type: 'planBrief' },
    { type: 'planSummary' },
  ]

  for (const block of plan.blocks) {
    if (!block.stepId) content.push(blockNode(block, editable))
  }

  plan.steps.forEach((step, index) => {
    content.push({ type: 'stepHeading', attrs: { stepId: step.id, ordinal: index + 1 } })
    for (const block of plan.blocks) {
      if (block.stepId === step.id) content.push(blockNode(block, editable))
    }
  })

  return { type: 'doc', content }
}

function blockNode(block: PlanBlock, editable: boolean): JSONContent {
  if (!editable || !PROSE_KINDS.includes(block.type)) {
    return { type: 'planBlock', attrs: { blockId: block.id } }
  }

  const content = markdownToInline(textOf(block))
  return {
    type: 'proseBlock',
    attrs: { blockId: block.id, kind: block.type, meta: metaOf(block) },
    // An empty node is invalid in ProseMirror, so an empty block carries no content at all.
    ...(content.length ? { content } : {}),
  }
}

function textOf(block: PlanBlock): string {
  if ('text' in block.payload && typeof block.payload.text === 'string') return block.payload.text
  return ''
}

/** Everything the payload carries besides the text, kept on the node so a save can rebuild it. */
function metaOf(block: PlanBlock): Record<string, unknown> {
  switch (block.type) {
    case 'heading':
      return { level: block.payload.level }
    case 'callout':
      return { tone: block.payload.tone, title: block.payload.title }
    case 'risk':
      return { level: block.payload.level }
    default:
      return {}
  }
}
