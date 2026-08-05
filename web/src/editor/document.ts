import type { JSONContent } from '@tiptap/core'

import type { DocumentBlock, PlanDocumentBody } from '@/api/client'
import type { BlockType, Plan, PlanBlock } from '@/api/types'
import { isListContainer, listNodes, listRows, MAX_INDENT, type ListRow } from '@/editor/lists'
import { fromMarkdown, toMarkdown } from '@/editor/markdownInline'

/**
 * The kinds a person edits. Everything else is the agent's to write, so it rides through the
 * document in a `planBlock` with its payload untouched and comes back out exactly as it went in —
 * which is why a block type with no renderer is still safe to open.
 */
const PROSE = new Set<BlockType>([
  'note',
  'heading',
  'list_item',
  'quote',
  'divider',
  'callout',
  'risk',
])

/**
 * Whether a top-level node becomes a block on the wire. Both directions ask this one function,
 * because a save that drops a block the id walk still counts is a save that re-mints every id
 * after it.
 */
export function emits(node: JSONContent): boolean {
  switch (node.type) {
    case 'horizontalRule':
    case 'planBlock':
      return true
    case 'blockquote':
    case 'callout':
    case 'risk':
      return proseOf(node) !== ''
    // A block emptied to nothing is a block the reviewer backspaced away.
    case 'paragraph':
    case 'heading':
      return toMarkdown(node.content).trim() !== ''
    default:
      return false
  }
}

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
    content.push(PROSE.has(block.type) ? nodeFor(block) : carried(block))
  }
  flush()

  // A document may never be empty, and an empty one is a plan waiting to be written into.
  return { type: 'doc', content: content.length ? content : [{ type: 'paragraph' }] }
}

const carried = (block: PlanBlock): JSONContent => ({
  type: 'planBlock',
  attrs: { blockId: block.id, kind: block.type, payload: block.payload },
})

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

    // Whether this node is a block at all is one question, asked in one place — see emits.
    if (!emits(node)) continue

    switch (node.type) {
      case 'planBlock':
        push(id, String(node.attrs?.kind ?? '') as BlockType, node.attrs?.payload ?? {})
        break
      case 'horizontalRule':
        push(id, 'divider', {})
        break
      case 'blockquote':
        push(id, 'quote', { text: proseOf(node) })
        break
      case 'callout':
        push(id, 'callout', {
          tone: String(node.attrs?.tone ?? 'info'),
          title: String(node.attrs?.title ?? '').trim(),
          text: proseOf(node),
        })
        break
      case 'risk':
        push(id, 'risk', { level: String(node.attrs?.level ?? 'med'), text: proseOf(node) })
        break
      case 'heading':
        push(id, 'heading', { level: inRange(node.attrs?.level), text: toMarkdown(node.content).trim() })
        break
      default:
        push(id, 'note', { text: toMarkdown(node.content).trim() })
    }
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
