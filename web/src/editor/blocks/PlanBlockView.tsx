import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { BlockType, PlanBlock } from '@/api/types'
import { ApiContractBlock } from '@/editor/blocks/ApiContractBlock'
import { CodeBlock } from '@/editor/blocks/CodeBlock'
import { DataModelBlock } from '@/editor/blocks/DataModelBlock'
import { DiagramBlock } from '@/editor/blocks/DiagramBlock'
import { DiffBlock } from '@/editor/blocks/DiffBlock'
import { FileTreeBlock } from '@/editor/blocks/FileTreeBlock'
import { OpenQuestionBlock } from '@/editor/blocks/OpenQuestionBlock'

/**
 * Every block the reviewer reads but does not write. The agent authors these over MCP, so the
 * node carries its payload untouched and this only chooses how to draw it — which is why a new
 * block type needs a component here and nothing else.
 *
 * `open_question` is the exception the rule exists for: the reviewer answers it, and the answer
 * goes back into the same payload through the same document save as any other edit.
 */
export function PlanBlockView({ node, editor, getPos, updateAttributes }: NodeViewProps) {
  const kind = String(node.attrs.kind ?? '') as BlockType
  const payload = (node.attrs.payload ?? {}) as PlanBlock['payload']

  return (
    <NodeViewWrapper as="div" data-plan-block={kind} contentEditable={false}>
      {kind === 'open_question' ? (
        <OpenQuestionBlock
          payload={payload as never}
          firstNumber={questionsBefore(editor, getPos) + 1}
          editable={editor.isEditable}
          onAnswer={(questions) => updateAttributes({ payload: { ...payload, questions } })}
        />
      ) : (
        render(kind, payload)
      )}
    </NodeViewWrapper>
  )
}

/**
 * How many questions the document asks before this block. Numbering runs across the plan rather
 * than restarting per block, because a reviewer refers to "question 5", not to a block.
 */
function questionsBefore(editor: NodeViewProps['editor'], getPos: NodeViewProps['getPos']): number {
  const at = getPos()
  if (at === undefined) return 0

  let seen = 0
  editor.state.doc.forEach((child, offset) => {
    if (offset < at && child.type.name === 'planBlock' && child.attrs.kind === 'open_question') {
      seen += (child.attrs.payload?.questions ?? []).length
    }
  })
  return seen
}

function render(kind: BlockType, payload: PlanBlock['payload']) {
  switch (kind) {
    case 'code':
      return <CodeBlock payload={payload as never} />
    case 'diff':
      return <DiffBlock payload={payload as never} />
    case 'api_contract':
      return <ApiContractBlock payload={payload as never} />
    case 'data_model':
      return <DataModelBlock payload={payload as never} />
    case 'diagram':
      return <DiagramBlock payload={payload as never} />
    case 'file_tree':
      return <FileTreeBlock payload={payload as never} />
    default:
      return <Pending kind={kind} />
  }
}

/** No renderer yet. It says so rather than showing nothing, and the block is saved back intact. */
function Pending({ kind }: { kind: BlockType }) {
  return (
    <div className="my-3.5 rounded-lg border border-dashed border-line px-3 py-2 text-2xs text-ink-3">
      {kind} — no renderer yet
    </div>
  )
}
