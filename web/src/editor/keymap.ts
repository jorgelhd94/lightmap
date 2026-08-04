import { Extension } from '@tiptap/core'
import { NodeSelection } from '@tiptap/pm/state'

import { seedPayload } from '@/editor/seeds'

/**
 * Until prose blocks carry real text (TODO 2b), the keyboard works on the selected block instead
 * of inside it: Enter appends a note below, Backspace removes an empty selection, and the picker
 * has a shortcut so adding a block never requires reaching for the mouse.
 */
export const PlanKeymap = Extension.create({
  name: 'planKeymap',

  addKeyboardShortcuts() {
    const insertNoteBelow = () => {
      const { state } = this.editor
      const selection = state.selection
      if (!(selection instanceof NodeSelection) || selection.node.type.name !== 'planBlock') {
        return false
      }
      return this.editor
        .chain()
        .insertContentAt(selection.from + selection.node.nodeSize, {
          type: 'planBlock',
          attrs: { blockId: '', draft: { type: 'note', payload: seedPayload('note') } },
        })
        .run()
    }

    return {
      Enter: insertNoteBelow,
      'Mod-Enter': insertNoteBelow,
      // Reuses the gutter's own popover, so the menu anchors where the reviewer is looking.
      '/': () => {
        const { selection } = this.editor.state
        if (!(selection instanceof NodeSelection)) return false
        const dom = this.editor.view.nodeDOM(selection.from)
        if (!(dom instanceof HTMLElement)) return false
        const insert = dom.querySelector<HTMLButtonElement>('[data-insert-block]')
        if (!insert) return false
        insert.click()
        return true
      },
    }
  },
})
