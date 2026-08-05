import type { JSONContent } from '@tiptap/core'
import type { Node as ProseMirrorNode } from '@tiptap/pm/model'
import type { Editor } from '@tiptap/react'

import type { Plan } from '@/api/types'
import { emits } from '@/editor/document'
import { isListContainer } from '@/editor/lists'

const ITEMS = new Set(['listItem', 'taskItem'])

/**
 * A block the reviewer just created has no id until the server answers. Without writing the
 * minted id back into the node, the next save would send it as new again and mint a second one.
 *
 * The server returns blocks in document order, which is the same order the wire nodes were built
 * in, so walking both in step is enough to pair them. This walk has to skip exactly what toWire
 * skips: a list carries no id of its own, and every id inside it belongs to one item.
 */
export function syncIds(editor: Editor, saved: Plan) {
  const minted = saved.blocks.map((block) => block.id)
  const assignments: { pos: number; id: string }[] = []
  let next = 0

  const claim = (node: ProseMirrorNode, pos: number) => {
    const id = minted[next++]
    if (id && node.attrs.blockId !== id) assignments.push({ pos, id })
  }

  editor.state.doc.descendants((node, pos, parent) => {
    const name = node.type.name

    if (isListContainer(name)) return true
    if (ITEMS.has(name)) {
      // The item's own paragraph, not the sublist under it, is what decides whether it is a block.
      if (node.firstChild?.textContent.trim()) claim(node, pos)
      return true
    }
    if (parent !== editor.state.doc) return false

    // Asked of toWire's own rule rather than restated here: a walk that counts a block the save
    // dropped assigns every id after it to the wrong node.
    if (!emits(node.toJSON() as JSONContent)) return false
    claim(node, pos)
    return false
  })

  if (assignments.length === 0) return

  const tr = editor.state.tr.setMeta('addToHistory', false)
  for (const { pos, id } of assignments) tr.setNodeAttribute(pos, 'blockId', id)
  editor.view.dispatch(tr)
}
