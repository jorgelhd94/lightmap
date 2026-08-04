import type { Editor } from '@tiptap/react'

import type { Plan } from '@/api/types'

/**
 * A block the reviewer just created has no id until the server answers. Without writing the
 * minted id back into the node, the next save would send it as new again and mint a second one.
 *
 * The server returns blocks in document order, which is the same order the wire nodes were built
 * in, so walking both in step is enough to pair them.
 */
export function syncIds(editor: Editor, saved: Plan) {
  const minted = saved.blocks.map((block) => block.id)
  let next = 0
  const assignments: { pos: number; id: string }[] = []

  editor.state.doc.forEach((node, pos) => {
    if (node.type.name === 'stepMarker') return
    if (node.type.name === 'paragraph' || node.type.name === 'heading') {
      // An empty block was dropped from the wire, so it consumes no id.
      if (!node.textContent.trim()) return
    }

    const id = minted[next++]
    if (id && node.attrs.blockId !== id) assignments.push({ pos, id })
  })

  if (assignments.length === 0) return

  const tr = editor.state.tr.setMeta('addToHistory', false)
  for (const { pos, id } of assignments) tr.setNodeAttribute(pos, 'blockId', id)
  editor.view.dispatch(tr)
}
