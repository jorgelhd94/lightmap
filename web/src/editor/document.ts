import type { JSONContent } from '@tiptap/core'

import type { DocumentBlock, PlanDocumentBody } from '@/api/client'
import type { Plan, PlanBlock } from '@/api/types'

/** The two kinds this editor owns. Everything else rides through untouched. */
const EDITABLE = new Set(['note', 'heading'])

/** A plan is one flat list of blocks, and the order they are in is the whole structure. */
export function toProseMirror(plan: Plan): JSONContent {
  const content = plan.blocks.map(nodeFor)

  // A document may never be empty, and an empty one is a plan waiting to be written into.
  return { type: 'doc', content: content.length ? content : [{ type: 'paragraph' }] }
}

function nodeFor(block: PlanBlock): JSONContent {
  if (!EDITABLE.has(block.type)) {
    return { type: 'pendingBlock', attrs: { blockId: block.id, kind: block.type } }
  }

  const text = 'text' in block.payload ? block.payload.text : ''
  const content = text ? [{ type: 'text', text }] : undefined

  if (block.type === 'heading') {
    const level = block.payload.level === 3 ? 3 : 2
    return { type: 'heading', attrs: { blockId: block.id, level }, content }
  }
  return { type: 'paragraph', attrs: { blockId: block.id }, content }
}

/** Back onto the wire, in document order — which is the order the server stores them in. */
export function toWire(plan: Plan, doc: JSONContent): PlanDocumentBody {
  const known = new Map(plan.blocks.map((block) => [block.id, block]))
  const blocks: DocumentBlock[] = []
  // Enter splits a block, and both halves briefly claim the same id until the save answers.
  const claimed = new Set<string>()

  for (const node of doc.content ?? []) {
    const id = String(node.attrs?.blockId ?? '')

    if (node.type === 'pendingBlock') {
      const block = known.get(id)
      if (block) blocks.push({ id: block.id, type: block.type, payload: block.payload })
      continue
    }

    if (node.type !== 'paragraph' && node.type !== 'heading') continue

    const text = plainText(node)
    // A block emptied to nothing is a block the reviewer backspaced away.
    if (!text) continue

    const fresh = !id || claimed.has(id)
    if (!fresh) claimed.add(id)

    blocks.push({
      id: fresh ? '' : id,
      type: node.type === 'heading' ? 'heading' : 'note',
      payload:
        node.type === 'heading'
          ? { level: node.attrs?.level === 3 ? 3 : 2, text }
          : { text },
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

function plainText(node: JSONContent): string {
  return (node.content ?? [])
    .map((child) => (child.type === 'text' ? (child.text ?? '') : ''))
    .join('')
    .trim()
}
