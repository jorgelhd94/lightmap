import { Extension, type Range } from '@tiptap/core'
import type { Editor } from '@tiptap/react'
import Suggestion from '@tiptap/suggestion'

import { BLOCK_GROUPS, type BlockChoice, type BlockGroup } from '@/editor/BlockMenu'

export interface SlashState {
  groups: BlockGroup[]
  /** Viewport coordinates of the "/" the menu hangs off, both edges so it can open either way. */
  at: { left: number; top: number; bottom: number }
  run: (choice: BlockChoice) => void
}

export interface SlashHandlers {
  onUpdate: (state: SlashState) => void
  onClose: () => void
  /** Returns true when the menu consumed the key, so typing keeps flowing when it did not. */
  onKeyDown: (event: KeyboardEvent) => boolean
}

function matching(query: string): BlockGroup[] {
  const needle = query.trim().toLowerCase()
  if (!needle) return BLOCK_GROUPS
  return BLOCK_GROUPS.map((group) => ({
    ...group,
    choices: group.choices.filter((c) => c.label.toLowerCase().includes(needle)),
  })).filter((group) => group.choices.length > 0)
}

/**
 * "/" opens the same block menu the + does. The chosen block replaces the slash and the query
 * typed after it, so the command never survives as text in the document.
 */
export const SlashCommand = Extension.create<{ handlers: SlashHandlers | null }>({
  name: 'slashCommand',

  addOptions() {
    return { handlers: null }
  },

  addProseMirrorPlugins() {
    const handlers = this.options.handlers
    if (!handlers) return []

    return [
      Suggestion<BlockChoice>({
        editor: this.editor,
        char: '/',
        startOfLine: false,
        // Most labels are two words, so "/file map" has to reach File map. A query that matches
        // nothing closes the menu anyway, which is what keeps a stray slash in prose harmless.
        allowSpaces: true,
        items: ({ query }) => matching(query).flatMap((group) => group.choices),
        render: () => ({
          onStart: (props) => emit(this.editor, handlers, props),
          onUpdate: (props) => emit(this.editor, handlers, props),
          onKeyDown: ({ event }) => handlers.onKeyDown(event),
          onExit: () => handlers.onClose(),
        }),
      }),
    ]
  },
})

interface SuggestionProps {
  query: string
  range: Range
}

function emit(editor: Editor, handlers: SlashHandlers, props: SuggestionProps) {
  const groups = matching(props.query)
  if (groups.length === 0) {
    handlers.onClose()
    return
  }
  // Asked of the editor rather than taken from the decoration node: coordsAtPos always answers,
  // and a menu that silently fails to place itself is a menu that never appears.
  const coords = editor.view.coordsAtPos(props.range.from)

  handlers.onUpdate({
    groups,
    at: { left: coords.left, top: coords.top, bottom: coords.bottom },
    run: (choice) => {
      editor.chain().focus().deleteRange(props.range).insertContent(choice.node).run()
    },
  })
}
