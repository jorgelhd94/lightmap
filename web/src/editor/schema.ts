import { InputRule, Node } from '@tiptap/core'
import { Heading } from '@tiptap/extension-heading'
import { Paragraph } from '@tiptap/extension-paragraph'
import { Text } from '@tiptap/extension-text'
import { Dropcursor } from '@tiptap/extensions'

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

/**
 * Level 1 belongs to the plan title, which lives outside the body, so "# " makes the largest
 * in-document heading — which the domain stores as level 2.
 */
export const HeadingBlock = Heading.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
  // Not textblockTypeInputRule: it replaces the node's attributes, which would drop blockId and
  // turn a retype into a death and a birth — losing the block's comments with it.
  addInputRules() {
    return [
      new InputRule({
        find: /^(#{1,2})\s$/,
        handler: ({ state, range, match, chain }) => {
          const level = (match[1] ?? '#').length === 1 ? 2 : 3
          const attrs = { ...state.doc.resolve(range.from).parent.attrs, level }
          chain().deleteRange(range).setNode(this.name, attrs).run()
        },
      }),
    ]
  },
}).configure({ levels: [2, 3] })

/** Where the block would land. `color: false` leaves the colour to the token in document.css. */
export const DropIndicator = Dropcursor.configure({ color: false, width: 2, class: 'lm-drop' })

export const planSchema = [DocNode, Text, ParagraphBlock, HeadingBlock, DropIndicator]
