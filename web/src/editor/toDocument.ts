import type { JSONContent } from '@tiptap/core'

import type { DocumentNode, PlanDocumentBody } from '@/api/client'
import type { BlockType, Plan, PlanBlock } from '@/api/types'
import { inlineToMarkdown, markdownToInline, sameInline } from '@/editor/markdown'
import { seedPayload } from '@/editor/seeds'

/**
 * The editor document back onto the wire. Ownership is never stated — the server derives it from
 * the step above, which is the same walk `documentOf` produced, so the two cannot disagree.
 */
export function toDocument(plan: Plan, doc: JSONContent): PlanDocumentBody {
  const blocks = new Map(plan.blocks.map((block) => [block.id, block]))
  const steps = new Map(plan.steps.map((step) => [step.id, step]))
  const nodes: DocumentNode[] = []

  // Enter splits a prose block, and both halves briefly claim the same id until the save lands.
  const claimed = new Set<string>()

  for (const node of doc.content ?? []) {
    if (node.type === 'proseBlock') {
      const id = String(node.attrs?.blockId ?? '')
      const kind = String(node.attrs?.kind ?? 'note') as BlockType
      const meta = (node.attrs?.meta ?? {}) as Record<string, unknown>
      const text = proseText(node.content ?? [], blocks.get(id))

      // A block emptied to nothing is a block the reviewer deleted by backspacing it away.
      if (!text) continue

      const fresh = !id || claimed.has(id)
      if (!fresh) claimed.add(id)
      nodes.push({
        kind: 'block',
        id: fresh ? '' : id,
        type: kind,
        payload: prosePayload(kind, meta, text),
      })
      continue
    }

    if (node.type === 'stepHeading') {
      const step = steps.get(String(node.attrs?.stepId ?? ''))
      if (!step) continue
      nodes.push({
        kind: 'step',
        id: step.id,
        title: step.title,
        rationale: step.rationale,
        risk: step.risk,
        refs: step.refs,
        parents: step.parentIds,
      })
      continue
    }

    if (node.type !== 'planBlock') continue

    const id = String(node.attrs?.blockId ?? '')
    const draft = node.attrs?.draft as { type: BlockType; payload?: unknown } | null | undefined
    const existing = blocks.get(id)

    // A draft is a local edit the server has not seen: a retype keeps the id, an insert has none.
    if (draft) {
      nodes.push({
        kind: 'block',
        id: existing ? existing.id : '',
        type: draft.type,
        payload: draft.payload ?? seedPayload(draft.type),
      })
      continue
    }

    if (existing) {
      nodes.push({ kind: 'block', id: existing.id, type: existing.type, payload: existing.payload })
    }
  }

  return {
    revision: plan.revision,
    title: plan.title,
    summary: plan.summary,
    language: plan.language,
    nodes,
  }
}

/** Rebuilds the payload a prose kind expects from the node's text plus what it kept in meta. */
function prosePayload(kind: BlockType, meta: Record<string, unknown>, text: string): unknown {
  switch (kind) {
    case 'heading':
      return { level: meta.level === 3 ? 3 : 2, text }
    case 'callout':
      return { tone: (meta.tone as string) || 'info', title: (meta.title as string) || undefined, text }
    case 'risk':
      return { level: (meta.level as string) || 'med', text }
    default:
      return { text }
  }
}

/**
 * Serialising escapes `_ * [ ] ~`, so a block nobody touched is written back exactly as it came.
 * Without this every save would rewrite the reviewer's prose and invent a change list.
 */
function proseText(content: JSONContent[], original: PlanBlock | undefined): string {
  const stored =
    original && 'text' in original.payload && typeof original.payload.text === 'string'
      ? original.payload.text
      : ''
  if (stored && sameInline(markdownToInline(stored), content)) return stored
  return inlineToMarkdown(content).trim()
}
