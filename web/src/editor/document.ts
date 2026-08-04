import type { JSONContent } from '@tiptap/core'

import type { DocumentNode, PlanDocumentBody } from '@/api/client'
import type { Plan, PlanBlock } from '@/api/types'

/** The two kinds this editor owns. Everything else rides through untouched. */
const EDITABLE = new Set(['note', 'heading'])

/**
 * A plan becomes one flat list of nodes: plan-level blocks, then each step followed by its own.
 * Ownership is position — the same walk the server does when it reads the document back.
 */
export function toProseMirror(plan: Plan): JSONContent {
  const content: JSONContent[] = []

  for (const block of plan.blocks) {
    if (!block.stepId) content.push(nodeFor(block))
  }
  plan.steps.forEach((step, index) => {
    content.push({
      type: 'stepMarker',
      attrs: {
        stepId: step.id,
        ordinal: index + 1,
        title: step.title,
        rationale: step.rationale,
        risk: step.risk,
        refs: step.refs,
        parents: step.parentIds,
      },
    })
    for (const block of plan.blocks) {
      if (block.stepId === step.id) content.push(nodeFor(block))
    }
  })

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

/**
 * Back onto the wire. A block never states its owner: the server derives it from the step above,
 * so the document and the stored ownership cannot disagree.
 */
export function toWire(plan: Plan, doc: JSONContent): PlanDocumentBody {
  const known = new Map(plan.blocks.map((block) => [block.id, block]))
  const steps = new Map(plan.steps.map((step) => [step.id, step]))
  const nodes: DocumentNode[] = []
  // Enter splits a block, and both halves briefly claim the same id until the save answers.
  const claimed = new Set<string>()

  for (const node of doc.content ?? []) {
    const id = String(node.attrs?.blockId ?? '')

    if (node.type === 'stepMarker') {
      const stepId = String(node.attrs?.stepId ?? '')
      if (!steps.has(stepId)) continue
      nodes.push({
        kind: 'step',
        id: stepId,
        title: String(node.attrs?.title ?? ''),
        rationale: String(node.attrs?.rationale ?? ''),
        risk: node.attrs?.risk,
        refs: node.attrs?.refs ?? [],
        parents: node.attrs?.parents ?? [],
      })
      continue
    }

    if (node.type === 'pendingBlock') {
      const block = known.get(id)
      if (block) nodes.push({ kind: 'block', id: block.id, type: block.type, payload: block.payload })
      continue
    }

    if (node.type !== 'paragraph' && node.type !== 'heading') continue

    const text = plainText(node)
    // A block emptied to nothing is a block the reviewer backspaced away.
    if (!text) continue

    const fresh = !id || claimed.has(id)
    if (!fresh) claimed.add(id)

    nodes.push({
      kind: 'block',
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
    nodes,
  }
}

function plainText(node: JSONContent): string {
  return (node.content ?? [])
    .map((child) => (child.type === 'text' ? (child.text ?? '') : ''))
    .join('')
    .trim()
}
