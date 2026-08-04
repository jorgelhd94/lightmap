import { InputRule, Node } from '@tiptap/core'
import { Heading } from '@tiptap/extension-heading'
import { Paragraph } from '@tiptap/extension-paragraph'
import { Text } from '@tiptap/extension-text'
import { Dropcursor, UndoRedo } from '@tiptap/extensions'

/** A block the server already knows. Splitting must not copy it, or two nodes claim one id. */
const identity = {
  blockId: { default: '', keepOnSplit: false, rendered: false },
}

export const DocNode = Node.create({
  name: 'doc',
  topNode: true,
  content: 'block+',
})

/** The default block: pressing Enter anywhere yields one. It is the `note` kind on the wire. */
export const ParagraphBlock = Paragraph.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
})

/** The three in-document levels. Level 1 is the plan title, which lives above the rule. */
export const HEADING_LEVELS = [2, 3, 4] as const

/** What the writer types maps onto what the domain stores: "#" is the biggest heading here. */
export const levelForHashes = (hashes: number) => Math.min(hashes + 1, 4)

export const HeadingBlock = Heading.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
  // Not textblockTypeInputRule: it replaces the node's attributes, which would drop blockId and
  // turn a retype into a death and a birth — losing the block's comments with it.
  addInputRules() {
    return [
      new InputRule({
        find: /^(#{1,3})\s$/,
        handler: ({ state, range, match, chain }) => {
          const level = levelForHashes((match[1] ?? '#').length)
          const attrs = { ...state.doc.resolve(range.from).parent.attrs, level }
          chain().deleteRange(range).setNode(this.name, attrs).run()
        },
      }),
    ]
  },
}).configure({ levels: [...HEADING_LEVELS] })

/** Where the block would land. `color: false` leaves the colour to the token in document.css. */
export const DropIndicator = Dropcursor.configure({ color: false, width: 2, class: 'lm-drop' })

/** Ctrl/Cmd+Z. Nothing else provides it: this editor is assembled extension by extension. */
export const History = UndoRedo

export const planSchema = [DocNode, Text, ParagraphBlock, HeadingBlock, DropIndicator, History]
