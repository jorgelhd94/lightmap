import type { PlanBlock } from '@/api/types'

const MAX = 60

/**
 * What a block is called when it has to be named away from the document — in a comment card, say.
 * Prose answers with its own words; a structured block answers with the thing it is about, which
 * is the route, the table or the file, never a generic type name.
 */
export function blockLabel(block: PlanBlock): string {
  switch (block.type) {
    case 'heading':
      return `Heading · ${clip(block.payload.text)}`
    case 'note':
      return clip(block.payload.text)
    case 'quote':
      return `Quote · ${clip(block.payload.text)}`
    case 'list_item':
      return `Item · ${clip(block.payload.text)}`
    case 'callout':
      return `Callout · ${clip(block.payload.title || block.payload.text)}`
    case 'divider':
      return 'Divider'
    case 'api_contract':
      return `${block.payload.method} ${block.payload.route}`
    case 'data_model':
      return `Model · ${block.payload.name}`
    case 'code':
      return `Code · ${block.payload.filename || block.payload.language || 'snippet'}`
    case 'diff':
      return `Diff · ${block.payload.filename}`
    case 'diagram':
      return `Diagram · ${clip(block.payload.caption || 'Mermaid')}`
    case 'file_tree':
      return `Files · ${block.payload.root || `${block.payload.entries.length} entries`}`
    case 'open_question': {
      const first = block.payload.questions[0]?.q ?? ''
      const more = block.payload.questions.length - 1
      return `Question · ${clip(first)}${more > 0 ? ` (+${more})` : ''}`
    }
  }
}

/** Blocks by id, so a comment can name what it points at without scanning the document. */
export function labelsById(blocks: PlanBlock[]): Record<string, string> {
  const labels: Record<string, string> = {}
  for (const block of blocks) labels[block.id] = blockLabel(block)
  return labels
}

function clip(text: string): string {
  const flat = text.replace(/\s+/g, ' ').trim()
  return flat.length > MAX ? `${flat.slice(0, MAX - 1)}…` : flat
}
