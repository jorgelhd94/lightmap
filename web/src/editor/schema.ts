import { InputRule, Node } from '@tiptap/core'
import { Heading } from '@tiptap/extension-heading'
import { Paragraph } from '@tiptap/extension-paragraph'
import { Text } from '@tiptap/extension-text'
import { ReactNodeViewRenderer } from '@tiptap/react'

import { PendingBlockView } from '@/editor/nodeviews/PendingBlockView'
import { StepMarkerView } from '@/editor/nodeviews/StepMarkerView'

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

/**
 * A step owns the blocks below it. Its fields ride on the node rather than being read from the
 * plan at save time, so the document save stays the only writer and nothing can race it.
 */
export const StepMarker = Node.create({
  name: 'stepMarker',
  group: 'block',
  atom: true,
  selectable: false,
  addAttributes: () => ({
    stepId: { default: '' },
    ordinal: { default: 1 },
    title: { default: '' },
    rationale: { default: '' },
    risk: { default: 'low' },
    refs: { default: [] as string[] },
    parents: { default: [] as string[] },
  }),
  parseHTML: () => [{ tag: 'div[data-step-marker]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', { 'data-step-marker': HTMLAttributes.stepId }],
  addNodeView: () => ReactNodeViewRenderer(StepMarkerView),
})

/**
 * Every kind not built yet. The save writes the whole document, so these have to ride through it
 * untouched — omitting them would delete them.
 */
export const PendingBlock = Node.create({
  name: 'pendingBlock',
  group: 'block',
  atom: true,
  selectable: false,
  addAttributes: () => ({ blockId: { default: '' }, kind: { default: '' } }),
  parseHTML: () => [{ tag: 'div[data-pending-block]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', { 'data-pending-block': HTMLAttributes.blockId }],
  addNodeView: () => ReactNodeViewRenderer(PendingBlockView),
})

export const planSchema = [DocNode, Text, ParagraphBlock, HeadingBlock, StepMarker, PendingBlock]
