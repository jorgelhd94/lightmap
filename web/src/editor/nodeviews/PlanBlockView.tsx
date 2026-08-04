import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { BlockType } from '@/api/types'
import { BlockBody } from '@/components/blocks/BlockBody'
import { CommentList } from '@/components/comments/CommentList'
import { convertPayload } from '@/editor/convert'
import { CommentGutter } from '@/editor/nodeviews/CommentGutter'
import { NodeGutter } from '@/editor/nodeviews/NodeGutter'
import { usePlanDoc } from '@/editor/PlanDocContext'
import { seedPayload } from '@/editor/seeds'

export function PlanBlockView({ node, editor, getPos, deleteNode }: NodeViewProps) {
  const blockId = String(node.attrs.blockId ?? '')
  const { block, plan, pending, commentsFor, isChangedBlock, onComment, onAnswer } = usePlanDoc()
  const current = block(blockId)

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

  const duplicate = () => {
    const at = getPos()
    if (at === undefined || !current) return
    editor
      .chain()
      .focus()
      .insertContentAt(at + node.nodeSize, {
        type: 'planBlock',
        attrs: { blockId: '', draft: { type: current.type, payload: current.payload } },
      })
      .run()
  }

  // updateAttributes targets the selection, which the menu never moved — set the node by position.
  const turnInto = (type: BlockType) => {
    const at = getPos()
    if (at === undefined || !current) return
    editor.commands.command(({ tr, dispatch }) => {
      if (dispatch) {
        tr.setNodeAttribute(at, 'draft', { type, payload: convertPayload(type, current.payload) })
      }
      return true
    })
  }

  if (!current) return <NodeViewWrapper as="div" className="lm-node group/node" />

  const comments = commentsFor({ blockId })

  return (
    <NodeViewWrapper
      as="div"
      className="lm-node group/node"
      data-block-type={current.type}
      data-changed={isChangedBlock(blockId) || undefined}
    >
      <NodeGutter
        type={current.type}
        onInsert={insertBelow}
        onTurnInto={turnInto}
        onDuplicate={duplicate}
        onDelete={deleteNode}
      />
      <CommentGutter
        count={comments.length}
        canComment={plan.actions.canComment}
        onComment={() => onComment({ kind: 'block', blockId })}
      />

      <BlockBody
        block={current}
        canAnswer={plan.actions.canComment}
        pending={pending}
        onAnswer={onAnswer}
      />

      {comments.length > 0 && <CommentList comments={comments} />}
    </NodeViewWrapper>
  )
}
