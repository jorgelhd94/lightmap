import { Node } from '@tiptap/core'
import { ReactNodeViewRenderer } from '@tiptap/react'

import { PlanBlockView } from '@/editor/nodeviews/PlanBlockView'
import { PlanBriefView } from '@/editor/nodeviews/PlanBriefView'
import { PlanSummaryView } from '@/editor/nodeviews/PlanSummaryView'
import { PlanTitleView } from '@/editor/nodeviews/PlanTitleView'
import { ProseBlockView } from '@/editor/nodeviews/ProseBlockView'
import { StepHeadingView } from '@/editor/nodeviews/StepHeadingView'

/**
 * Four nodes, not one per block type: every block is an atom whose payload lives in an attribute,
 * so the exhaustive switch in BlockRenderer stays the single place a type is dispatched.
 */
export const PlanTitleNode = Node.create({
  name: 'planTitle',
  group: 'block',
  atom: true,
  selectable: false,
  draggable: false,
  parseHTML: () => [{ tag: 'div[data-plan-title]' }],
  renderHTML: () => ['div', { 'data-plan-title': '' }],
  addNodeView: () => ReactNodeViewRenderer(PlanTitleView),
})

export const PlanSummaryNode = Node.create({
  name: 'planSummary',
  group: 'block',
  atom: true,
  selectable: false,
  draggable: false,
  parseHTML: () => [{ tag: 'div[data-plan-summary]' }],
  renderHTML: () => ['div', { 'data-plan-summary': '' }],
  addNodeView: () => ReactNodeViewRenderer(PlanSummaryView),
})

export const PlanBriefNode = Node.create({
  name: 'planBrief',
  group: 'block',
  atom: true,
  selectable: false,
  draggable: false,
  parseHTML: () => [{ tag: 'div[data-plan-brief]' }],
  renderHTML: () => ['div', { 'data-plan-brief': '' }],
  addNodeView: () => ReactNodeViewRenderer(PlanBriefView),
})

export const StepHeadingNode = Node.create({
  name: 'stepHeading',
  group: 'block',
  atom: true,
  draggable: true,
  addAttributes: () => ({
    stepId: { default: '' },
    ordinal: { default: 1 },
  }),
  parseHTML: () => [{ tag: 'div[data-step-id]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', { 'data-step-id': HTMLAttributes.stepId }],
  addNodeView: () => ReactNodeViewRenderer(StepHeadingView),
})

export const PlanBlockNode = Node.create({
  name: 'planBlock',
  group: 'block',
  atom: true,
  draggable: true,
  addAttributes: () => ({
    blockId: { default: '' },
    // A pending local change the next save turns into a real block; null once the server answers.
    draft: { default: null },
  }),
  parseHTML: () => [{ tag: 'div[data-block-id]' }],
  renderHTML: ({ HTMLAttributes }) => ['div', { 'data-block-id': HTMLAttributes.blockId }],
  addNodeView: () => ReactNodeViewRenderer(PlanBlockView),
})

/**
 * The prose kinds, in edit mode only. blockId does not survive a split — the half that Enter
 * creates is a new block, and copying the id would make two nodes claim to be the same one.
 */
export const ProseBlockNode = Node.create({
  name: 'proseBlock',
  group: 'block',
  content: 'inline*',
  defining: true,
  draggable: true,
  addAttributes: () => ({
    blockId: { default: '', keepOnSplit: false },
    kind: { default: 'note' },
    meta: { default: {} },
  }),
  parseHTML: () => [{ tag: 'div[data-prose-block]' }],
  renderHTML: ({ HTMLAttributes }) => [
    'div',
    { 'data-prose-block': HTMLAttributes.kind },
    0,
  ],
  addNodeView: () => ReactNodeViewRenderer(ProseBlockView),
})

/** Our own top node rather than @tiptap/extension-document: the content model is the schema. */
export const PlanDocumentNode = Node.create({
  name: 'doc',
  topNode: true,
  content: 'planTitle planBrief planSummary block*',
})

// ProseMirror requires a text type in every schema, even one whose nodes are all atoms.
export const TextNode = Node.create({ name: 'text', group: 'inline' })

export const planNodes = [
  PlanDocumentNode,
  TextNode,
  PlanTitleNode,
  PlanBriefNode,
  PlanSummaryNode,
  StepHeadingNode,
  PlanBlockNode,
]

/** Registered only in edit mode: reading a plan never needs a text-bearing node. */
export const editingNodes = [ProseBlockNode]
