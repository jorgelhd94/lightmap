import { Plugin, PluginKey } from '@tiptap/pm/state'
import { Decoration, DecorationSet } from '@tiptap/pm/view'

/** A patch is read line by line, and CSS has no notion of a line inside a text block. */
export function diffHighlight(typeName: string) {
  return new Plugin({
    key: new PluginKey('diffHighlight'),
    props: {
      decorations(state) {
        const decorations: Decoration[] = []

        state.doc.descendants((node, pos) => {
          if (node.type.name !== typeName) return true
          let at = pos + 1
          for (const line of node.textContent.split('\n')) {
            const marker = classOf(line)
            if (marker && line.length > 0) {
              decorations.push(Decoration.inline(at, at + line.length, { class: marker }))
            }
            at += line.length + 1
          }
          return false
        })

        return DecorationSet.create(state.doc, decorations)
      },
    },
  })
}

// "+++" and "---" are file headers, so they are tested before the single-character markers.
function classOf(line: string): string {
  if (line.startsWith('+++') || line.startsWith('---') || line.startsWith('@@')) return 'lm-diff-meta'
  if (line.startsWith('+')) return 'lm-diff-add'
  if (line.startsWith('-')) return 'lm-diff-del'
  return ''
}
