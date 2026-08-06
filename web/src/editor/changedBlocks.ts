import { Extension } from '@tiptap/core'
import { Plugin, PluginKey } from '@tiptap/pm/state'
import { Decoration, DecorationSet } from '@tiptap/pm/view'
import type { Editor } from '@tiptap/react'

const key = new PluginKey<Set<string>>('changedBlocks')

/**
 * Marks the blocks the agent touched since the reviewer last decided. A decoration rather than an
 * attribute: nothing about the mark belongs to the document, and a save must not carry it back.
 */
export const ChangedBlocks = Extension.create({
  name: 'changedBlocks',

  addProseMirrorPlugins() {
    return [
      new Plugin<Set<string>>({
        key,
        state: {
          init: () => new Set<string>(),
          apply: (tr, current) => tr.getMeta(key) ?? current,
        },
        props: {
          decorations(state) {
            const marked = key.getState(state)
            if (!marked?.size) return null

            const decorations: Decoration[] = []
            state.doc.forEach((node, pos) => {
              const id = String(node.attrs?.blockId ?? '')
              if (id && marked.has(id)) {
                decorations.push(Decoration.node(pos, pos + node.nodeSize, { class: 'lm-changed' }))
              }
            })
            return DecorationSet.create(state.doc, decorations)
          },
        },
      }),
    ]
  },
})

/** Dispatched from the page, because what counts as changed is the API's answer, not the editor's. */
export function markChanged(editor: Editor, ids: Set<string>) {
  editor.view.dispatch(editor.state.tr.setMeta(key, ids))
}
