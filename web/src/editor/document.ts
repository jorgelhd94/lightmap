import type { JSONContent } from '@tiptap/core'

import type { DocumentBlock, PlanDocumentBody } from '@/api/client'
import type { Plan, PlanBlock } from '@/api/types'

/**
 * The kinds this editor owns. A block of any other type has no renderer yet, so it is not put
 * into the document — and since a save writes the whole document, it does not survive one.
 */
const EDITABLE = new Set(['note', 'heading'])

/** A plan is one flat list of blocks, and the order they are in is the whole structure. */
export function toProseMirror(plan: Plan): JSONContent {
  const content = plan.blocks.filter((block) => EDITABLE.has(block.type)).map(nodeFor)

  // A document may never be empty, and an empty one is a plan waiting to be written into.
  return { type: 'doc', content: content.length ? content : [{ type: 'paragraph' }] }
}

function nodeFor(block: PlanBlock): JSONContent {
  const text = 'text' in block.payload ? block.payload.text : ''
  const content = text ? [{ type: 'text', text }] : undefined

  if (block.type === 'heading') {
    return { type: 'heading', attrs: { blockId: block.id, level: inRange(block.payload.level) }, content }
  }
  return { type: 'paragraph', attrs: { blockId: block.id }, content }
}

/** Back onto the wire, in document order — which is the order the server stores them in. */
export function toWire(plan: Plan, doc: JSONContent): PlanDocumentBody {
  const blocks: DocumentBlock[] = []
  // Enter splits a block, and both halves briefly claim the same id until the save answers.
  const claimed = new Set<string>()

  for (const node of doc.content ?? []) {
    const id = String(node.attrs?.blockId ?? '')

    if (node.type !== 'paragraph' && node.type !== 'heading') continue

    const text = plainText(node)
    // A block emptied to nothing is a block the reviewer backspaced away.
    if (!text) continue

    const fresh = !id || claimed.has(id)
    if (!fresh) claimed.add(id)

    blocks.push({
      id: fresh ? '' : id,
      type: node.type === 'heading' ? 'heading' : 'note',
      payload: node.type === 'heading' ? { level: inRange(node.attrs?.level), text } : { text },
    })
  }

  return {
    revision: plan.revision,
    title: plan.title,
    summary: plan.summary,
    language: plan.language,
    blocks,
  }
}

/** The domain refuses anything outside 2–4, so a stray level is clamped rather than rejected. */
function inRange(level: unknown): number {
  return Math.min(Math.max(Number(level) || 2, 2), 4)
}

function plainText(node: JSONContent): string {
  return (node.content ?? [])
    .map((child) => (child.type === 'text' ? (child.text ?? '') : ''))
    .join('')
    .trim()
}
