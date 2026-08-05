import { InputRule, Node, mergeAttributes } from '@tiptap/core'
import { Blockquote } from '@tiptap/extension-blockquote'
import { Bold } from '@tiptap/extension-bold'
import { Code } from '@tiptap/extension-code'
import { CodeBlockLowlight } from '@tiptap/extension-code-block-lowlight'
import { Heading } from '@tiptap/extension-heading'
import { HorizontalRule } from '@tiptap/extension-horizontal-rule'
import { Italic } from '@tiptap/extension-italic'
import { Link } from '@tiptap/extension-link'
import { BulletList, ListItem, ListKeymap, OrderedList, TaskItem, TaskList } from '@tiptap/extension-list'
import { Paragraph } from '@tiptap/extension-paragraph'
import { Strike } from '@tiptap/extension-strike'
import { Text } from '@tiptap/extension-text'
import { Dropcursor, UndoRedo } from '@tiptap/extensions'
import { Plugin } from '@tiptap/pm/state'
import { ReactNodeViewRenderer } from '@tiptap/react'
import { common, createLowlight } from 'lowlight'

import { diffHighlight } from '@/editor/diffHighlight'
import { CalloutView } from '@/editor/nodeviews/CalloutView'
import { DiffView } from '@/editor/nodeviews/DiffView'
import { FileMapView } from '@/editor/nodeviews/FileMapView'
import { FileTreeView } from '@/editor/nodeviews/FileTreeView'
import { FlowRefView } from '@/editor/nodeviews/FlowRefView'
import { RiskView } from '@/editor/nodeviews/RiskView'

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

/** One quote is one block, so it holds paragraphs and never a heading or a list of its own. */
export const QuoteBlock = Blockquote.extend({
  content: 'paragraph+',
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
})

/**
 * Highlighting runs in the document rather than over it: lowlight marks the tokens as decorations,
 * so the block's content stays the plain text the domain stores. `common` is highlight.js's usual
 * three dozen grammars, which is what a plan quotes.
 */
export const CodeBlockNode = CodeBlockLowlight.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
}).configure({ lowlight: createLowlight(common), defaultLanguage: 'text' })

export const DividerBlock = HorizontalRule.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
})

/**
 * The two blocks whose classification is part of what they say — a callout's tone, a risk's
 * level. Both are a rail over paragraphs, and both hand their chrome to a React node view so the
 * classification can be changed in place rather than being read-only decoration.
 */
const railBlock = (name: string, attrs: Record<string, { default: string }>) => ({
  name,
  group: 'block',
  content: 'paragraph+',
  defining: true,
  addAttributes: () => ({ ...identity, ...attrs }),
  parseHTML: () => [{ tag: `aside[data-${name}]` }],
  renderHTML: ({ HTMLAttributes }: { HTMLAttributes: Record<string, unknown> }) =>
    ['aside', mergeAttributes(HTMLAttributes, { [`data-${name}`]: '' }), 0] as const,
})

export const CalloutBlock = Node.create({
  ...railBlock('callout', { tone: { default: 'info' }, title: { default: '' } }),
  addNodeView() {
    return ReactNodeViewRenderer(CalloutView)
  },
})

export const RiskBlock = Node.create({
  ...railBlock('risk', { level: { default: 'med' } }),
  addNodeView() {
    return ReactNodeViewRenderer(RiskView)
  },
})

/**
 * The blocks with no prose at all: a file map, a tree, a flow reference. They are forms, so the
 * whole node is an atom and everything it says lives in its attributes — there is nothing for
 * ProseMirror to hold a cursor in.
 */
const formBlock = (name: string, attrs: Record<string, { default: unknown }>) => ({
  name,
  group: 'block',
  atom: true,
  selectable: true,
  draggable: true,
  addAttributes: () => ({ ...identity, ...attrs }),
  parseHTML: () => [{ tag: `section[data-${name}]` }],
  renderHTML: ({ HTMLAttributes }: { HTMLAttributes: Record<string, unknown> }) =>
    ['section', mergeAttributes(HTMLAttributes, { [`data-${name}`]: '' })] as const,
})

export const FileMapBlock = Node.create({
  ...formBlock('fileMap', { create: { default: [] }, modify: { default: [] }, delete: { default: [] } }),
  addNodeView() {
    return ReactNodeViewRenderer(FileMapView)
  },
})

export const FileTreeBlock = Node.create({
  ...formBlock('fileTree', { root: { default: '' }, entries: { default: [] } }),
  addNodeView() {
    return ReactNodeViewRenderer(FileTreeView)
  },
})

export const FlowRefBlock = Node.create({
  ...formBlock('flowRef', { entry: { default: '' }, depth: { default: 3 } }),
  addNodeView() {
    return ReactNodeViewRenderer(FlowRefView)
  },
})

/** A patch is code with a filename beside it, so the text is content and the name is a field. */
export const DiffBlock = Node.create({
  name: 'diff',
  group: 'block',
  content: 'text*',
  marks: '',
  code: true,
  defining: true,
  addAttributes() {
    return { ...identity, filename: { default: '' } }
  },
  parseHTML() {
    return [{ tag: 'section[data-diff] pre', preserveWhitespace: 'full' as const }]
  },
  renderHTML({ HTMLAttributes }) {
    return ['section', mergeAttributes(HTMLAttributes, { 'data-diff': '' }), ['pre', ['code', 0]]]
  },
  addProseMirrorPlugins() {
    return [diffHighlight(this.name)]
  },
  addNodeView() {
    return ReactNodeViewRenderer(DiffView)
  },
})

/**
 * One item is one block on the wire, so the id lives on the item and never on the list around it —
 * the list is drawn from the run of items, the way a section is drawn from a heading.
 */
export const BulletItems = BulletList
export const OrderedItems = OrderedList
export const TodoItems = TaskList
export const Item = ListItem.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
})

export const TodoItem = TaskItem.extend({
  addAttributes() {
    return { ...this.parent?.(), ...identity }
  },
}).configure({ nested: true })

/**
 * A plain click belongs to the caret — this is an editor, and a link you cannot get the cursor
 * into is a link you cannot fix. Ctrl/Cmd is what asks to follow it instead.
 */
export const FollowableLink = Link.extend({
  addStorage() {
    return { track: null as ((event: KeyboardEvent | MouseEvent) => void) | null }
  },

  // Window events, not the editor's: the modifier is often already held before the pointer
  // arrives, and the editor only hears keys once it has focus.
  onCreate() {
    const dom = this.editor.view.dom
    this.storage.track = (event: KeyboardEvent | MouseEvent) => {
      const follows = event.ctrlKey || event.metaKey
      if (dom.classList.contains('lm-follow') !== follows) dom.classList.toggle('lm-follow', follows)
    }
    for (const name of ['keydown', 'keyup', 'mousemove'] as const) {
      window.addEventListener(name, this.storage.track)
    }
  },

  onDestroy() {
    if (!this.storage.track) return
    for (const name of ['keydown', 'keyup', 'mousemove'] as const) {
      window.removeEventListener(name, this.storage.track)
    }
  },

  addProseMirrorPlugins() {
    return [
      ...(this.parent?.() ?? []),
      new Plugin({
        props: {
          handleClick(_view, _pos, event) {
            if (!event.ctrlKey && !event.metaKey) return false
            const href = (event.target as HTMLElement | null)?.closest('a')?.getAttribute('href')
            if (!href) return false
            window.open(href, '_blank', 'noopener,noreferrer')
            return true
          },
        },
      }),
    ]
  },
}).configure({ openOnClick: false, autolink: true, linkOnPaste: true })

/** Prose is markdown on the wire, and these are the five spans that survive the round trip. */
export const marks = [Bold, Italic, Strike, Code, FollowableLink]

/** Where the block would land. `color: false` leaves the colour to the token in document.css. */
export const DropIndicator = Dropcursor.configure({ color: false, width: 2, class: 'lm-drop' })

/** Ctrl/Cmd+Z. Nothing else provides it: this editor is assembled extension by extension. */
export const History = UndoRedo

export const planSchema = [
  DocNode,
  Text,
  ParagraphBlock,
  HeadingBlock,
  QuoteBlock,
  CodeBlockNode,
  DividerBlock,
  CalloutBlock,
  RiskBlock,
  FileMapBlock,
  FileTreeBlock,
  FlowRefBlock,
  DiffBlock,
  BulletItems,
  OrderedItems,
  TodoItems,
  Item,
  TodoItem,
  ListKeymap,
  ...marks,
  DropIndicator,
  History,
]
