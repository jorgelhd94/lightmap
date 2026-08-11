import type { JSONContent } from '@tiptap/core'

export type ListMarker = 'bullet' | 'ordered' | 'todo'

/** One `list_item` block: the flat form the wire stores, with nesting carried as a number. */
export interface ListRow {
  blockId: string
  marker: ListMarker
  checked: boolean
  indent: number
  content?: JSONContent[]
}

/** The domain refuses anything deeper; past this it is an outline, not a list. */
export const MAX_INDENT = 5

const CONTAINER: Record<ListMarker, string> = {
  bullet: 'bulletList',
  ordered: 'orderedList',
  todo: 'taskList',
}

const MARKER: Record<string, ListMarker> = {
  bulletList: 'bullet',
  orderedList: 'ordered',
  taskList: 'todo',
}

export const isListContainer = (type: string | undefined): boolean => type !== undefined && type in MARKER

/**
 * A run of flat rows becomes the nested lists ProseMirror wants. Consecutive rows sharing a
 * marker form one list, and a deeper row hangs off the item above it — which is why nothing on
 * the wire stores the list itself, only its items.
 */
export function listNodes(rows: ListRow[]): JSONContent[] {
  const ready = buildable(rows)
  const out: JSONContent[] = []

  let at = 0
  while (at < ready.length) {
    const [node, next] = takeList(ready, at, 0)
    // A run that consumed nothing would loop for ever, and a hang is worse than a dropped list.
    if (next <= at) break
    out.push(node)
    at = next
  }
  return out
}

/** Indents are a reviewer's, so they are made buildable rather than trusted: no gaps, no head start. */
function buildable(rows: ListRow[]): ListRow[] {
  let previous = -1
  return rows.map((row) => {
    const indent = Math.max(0, Math.min(row.indent, previous + 1, MAX_INDENT))
    previous = indent
    return { ...row, indent }
  })
}

function takeList(rows: ListRow[], from: number, indent: number): [JSONContent, number] {
  const items: JSONContent[] = []
  let marker: ListMarker = 'bullet'
  let at = from

  while (at < rows.length) {
    const row = rows[at]
    if (!row) break
    if (items.length === 0) marker = row.marker

    if (row.indent > indent) {
      const parent = items[items.length - 1]
      if (!parent) break
      const [nested, next] = takeList(rows, at, row.indent)
      parent.content = [...(parent.content ?? []), nested]
      at = next
      continue
    }
    if (row.indent < indent || row.marker !== marker) break
    items.push(itemNode(row))
    at += 1
  }
  return [{ type: CONTAINER[marker], content: items }, at]
}

function itemNode(row: ListRow): JSONContent {
  const paragraph: JSONContent = { type: 'paragraph', content: row.content }
  if (row.marker === 'todo') {
    return {
      type: 'taskItem',
      attrs: { blockId: row.blockId, checked: row.checked },
      content: [paragraph],
    }
  }
  return { type: 'listItem', attrs: { blockId: row.blockId }, content: [paragraph] }
}

/** And back: one list, however deep, becomes the rows the document stores. */
export function listRows(node: JSONContent, indent = 0): ListRow[] {
  const marker = MARKER[node.type ?? '']
  if (!marker) return []

  const rows: ListRow[] = []
  for (const item of node.content ?? []) {
    const children = item.content ?? []
    rows.push({
      blockId: String(item.attrs?.blockId ?? ''),
      marker,
      checked: Boolean(item.attrs?.checked),
      indent: Math.min(indent, MAX_INDENT),
      content: children.find((child) => child.type === 'paragraph')?.content,
    })
    for (const child of children) {
      if (isListContainer(child.type)) rows.push(...listRows(child, indent + 1))
    }
  }
  return rows
}
