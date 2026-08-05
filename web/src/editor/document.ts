import type { JSONContent } from '@tiptap/core'

import type { DocumentBlock, PlanDocumentBody } from '@/api/client'
import type { BlockType, Plan, PlanBlock } from '@/api/types'
import { isListContainer, listNodes, listRows, MAX_INDENT, type ListRow } from '@/editor/lists'
import { fromMarkdown, toMarkdown } from '@/editor/markdownInline'

/**
 * The kinds this editor owns. A block of any other type has no renderer yet, so it is not put
 * into the document — and since a save writes the whole document, it does not survive one.
 */
const EDITABLE = new Set<BlockType>([
  'note',
  'heading',
  'list_item',
  'quote',
  'divider',
  'code',
  'callout',
  'risk',
])

/** The blocks that hold prose as paragraphs: one stored line each, marks and all. */
const paragraphs = (text: string): JSONContent[] =>
  text.split('\n').map((line) => ({ type: 'paragraph', content: fromMarkdown(line) }))

const proseOf = (node: JSONContent): string =>
  (node.content ?? [])
    .map((paragraph) => toMarkdown(paragraph.content))
    .join('\n')
    .trim()

/** A plan is one flat list of blocks, and the order they are in is the whole structure. */
export function toProseMirror(plan: Plan): JSONContent {
  const content: JSONContent[] = []
  let pending: ListRow[] = []

  const flush = () => {
    if (pending.length === 0) return
    content.push(...listNodes(pending))
    pending = []
  }

  for (const block of plan.blocks) {
    if (!EDITABLE.has(block.type)) continue
    if (block.type === 'list_item') {
      pending.push({
        blockId: block.id,
        marker: block.payload.marker,
        checked: Boolean(block.payload.checked),
        indent: block.payload.indent ?? 0,
        content: fromMarkdown(block.payload.text),
      })
      continue
    }
    flush()
    content.push(nodeFor(block))
  }
  flush()

  // A document may never be empty, and an empty one is a plan waiting to be written into.
  return { type: 'doc', content: content.length ? content : [{ type: 'paragraph' }] }
}

function nodeFor(block: PlanBlock): JSONContent {
  const blockId = block.id

  switch (block.type) {
    case 'heading':
      return {
        type: 'heading',
        attrs: { blockId, level: inRange(block.payload.level) },
        content: fromMarkdown(block.payload.text),
      }
    case 'quote':
      return { type: 'blockquote', attrs: { blockId }, content: paragraphs(block.payload.text) }
    case 'callout':
      return {
        type: 'callout',
        attrs: { blockId, tone: block.payload.tone, title: block.payload.title ?? '' },
        content: paragraphs(block.payload.text),
      }
    case 'risk':
      return {
        type: 'risk',
        attrs: { blockId, level: block.payload.level },
        content: paragraphs(block.payload.text),
      }
    case 'divider':
      return { type: 'horizontalRule', attrs: { blockId } }
    case 'code':
      return {
        type: 'codeBlock',
        attrs: { blockId, language: block.payload.language || null },
        content: block.payload.content ? [{ type: 'text', text: block.payload.content }] : undefined,
      }
    default:
      return {
        type: 'paragraph',
        attrs: { blockId },
        content: fromMarkdown('text' in block.payload ? block.payload.text : ''),
      }
  }
}

/**
 * Back onto the wire, in document order — which is the order the server stores them in.
 *
 * `revision` is the one the open document was built from, never the newest the query has seen:
 * the blocks in hand only ever matched that one, and claiming a later number would walk a stale
 * document straight through the staleness check and delete whatever arrived in between.
 */
export function toWire(plan: Plan, doc: JSONContent, revision: number): PlanDocumentBody {
  const blocks: DocumentBlock[] = []
  // Enter splits a block, and both halves briefly claim the same id until the save answers.
  const claimed = new Set<string>()

  const push = (id: string, type: BlockType, payload: unknown) => {
    const fresh = !id || claimed.has(id)
    if (!fresh) claimed.add(id)
    blocks.push({ id: fresh ? '' : id, type, payload })
  }

  for (const node of doc.content ?? []) {
    const id = String(node.attrs?.blockId ?? '')

    if (isListContainer(node.type)) {
      for (const row of listRows(node)) {
        const text = toMarkdown(row.content).trim()
        if (!text) continue
        push(row.blockId, 'list_item', {
          marker: row.marker,
          text,
          checked: row.checked,
          indent: Math.min(row.indent, MAX_INDENT),
        })
      }
      continue
    }

    if (node.type === 'horizontalRule') {
      push(id, 'divider', {})
      continue
    }

    if (node.type === 'codeBlock') {
      const content = plainText(node)
      if (!content) continue
      push(id, 'code', { language: String(node.attrs?.language ?? '') || 'text', content })
      continue
    }

    if (node.type === 'blockquote' || node.type === 'callout' || node.type === 'risk') {
      const text = proseOf(node)
      // A callout with only a title says nothing, and the domain refuses it for the same reason.
      if (!text) continue
      if (node.type === 'blockquote') push(id, 'quote', { text })
      else if (node.type === 'callout') {
        push(id, 'callout', {
          tone: String(node.attrs?.tone ?? 'info'),
          title: String(node.attrs?.title ?? '').trim(),
          text,
        })
      } else push(id, 'risk', { level: String(node.attrs?.level ?? 'med'), text })
      continue
    }

    if (node.type !== 'paragraph' && node.type !== 'heading') continue

    const text = toMarkdown(node.content).trim()
    // A block emptied to nothing is a block the reviewer backspaced away.
    if (!text) continue

    if (node.type === 'heading') {
      push(id, 'heading', { level: inRange(node.attrs?.level), text })
      continue
    }
    push(id, 'note', { text })
  }

  return {
    revision,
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

/** A code block holds text and no marks, so its content is read straight off the child nodes. */
function plainText(node: JSONContent): string {
  return (node.content ?? [])
    .map((child) => (child.type === 'text' ? (child.text ?? '') : ''))
    .join('')
    .replace(/\s+$/, '')
}
