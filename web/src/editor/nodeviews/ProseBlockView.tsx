import { NodeViewContent, NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { BlockType, Risk } from '@/api/types'
import { CALLOUT_TONES } from '@/components/blocks/calloutTone'
import { CommentGutter } from '@/editor/nodeviews/CommentGutter'
import { NodeGutter } from '@/editor/nodeviews/NodeGutter'
import { usePlanDoc } from '@/editor/PlanDocContext'
import { seedPayload } from '@/editor/seeds'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

interface BlockMeta {
  /** A heading level (2 or 3) or a risk level, depending on the kind. */
  level?: number | string
  tone?: string
  title?: string
}

const HEADING = {
  2: 'mt-10 mb-1 text-[1.1875rem] font-semibold tracking-[-0.01em] text-ink',
  3: 'mt-6 mb-0.5 text-base font-semibold text-ink',
} as const

/**
 * The prose kinds in edit mode: the text is ProseMirror's, not a textarea's, which is what makes
 * typing, Enter and `/` work at all. The chrome around it stays the same as the reading view.
 */
export function ProseBlockView({ node, editor, getPos, deleteNode }: NodeViewProps) {
  const kind = String(node.attrs.kind ?? 'note') as BlockType
  const blockId = String(node.attrs.blockId ?? '')
  const meta = (node.attrs.meta ?? {}) as BlockMeta
  const { plan, commentsFor, isChangedBlock, onComment } = usePlanDoc()

  const insertBelow = (type: BlockType) => {
    const at = getPos()
    if (at === undefined) return
    editor
      .chain()
      .focus()
      .insertContentAt(at + node.nodeSize, {
        type: 'planBlock',
        attrs: { blockId: '', draft: { type, payload: seedPayload(type) } },
      })
      .run()
  }

  const comments = blockId ? commentsFor({ blockId }) : []

  return (
    <NodeViewWrapper
      as="div"
      className="lm-node group/node"
      data-block-type={kind}
      data-changed={(blockId && isChangedBlock(blockId)) || undefined}
    >
      <NodeGutter type={kind} onInsert={insertBelow} onDelete={deleteNode} />
      {blockId && (
        <CommentGutter
          count={comments.length}
          canComment={plan.actions.canComment}
          onComment={() => onComment({ kind: 'block', blockId })}
        />
      )}

      <Chrome kind={kind} meta={meta} />
    </NodeViewWrapper>
  )
}

function Chrome({ kind, meta }: { kind: BlockType; meta: BlockMeta }) {
  if (kind === 'heading') {
    const level = meta.level === 3 ? 3 : 2
    return <NodeViewContent as="div" className={HEADING[level]} />
  }

  if (kind === 'callout') {
    const tone = CALLOUT_TONES[(meta.tone ?? 'info') as keyof typeof CALLOUT_TONES] ?? CALLOUT_TONES.info
    return (
      <div className={cn('flex gap-3 rounded-md px-4 py-3', tone.fill)}>
        <tone.icon className={cn('mt-0.5 size-4 shrink-0', tone.accent)} aria-hidden />
        <NodeViewContent as="div" className="min-w-0 flex-1 text-sm leading-relaxed text-ink-2" />
      </div>
    )
  }

  if (kind === 'risk') {
    const risk = RISK_META[isRisk(meta.level) ? meta.level : 'med']
    return (
      <div className="flex gap-3 rounded-r-md border-l-2 border-danger bg-danger-soft/30 px-4 py-2.5">
        <risk.icon className={cn('mt-0.5 size-4 shrink-0', risk.text)} aria-hidden />
        <div className="min-w-0 flex-1 space-y-1">
          <p className={cn('text-2xs font-medium uppercase tracking-wider', risk.text)}>
            {risk.label}
          </p>
          <NodeViewContent as="div" className="text-sm leading-relaxed text-ink-2" />
        </div>
      </div>
    )
  }

  return <NodeViewContent as="div" className="text-doc text-ink" />
}

function isRisk(value: unknown): value is Risk {
  return value === 'low' || value === 'med' || value === 'high'
}
