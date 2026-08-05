import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { BlockType, PlanBlock } from '@/api/types'
import { CodeBlock } from '@/editor/blocks/CodeBlock'
import { DiffBlock } from '@/editor/blocks/DiffBlock'
import { FileTreeBlock } from '@/editor/blocks/FileTreeBlock'
import { FlowRefBlock } from '@/editor/blocks/FlowRefBlock'

/**
 * Every block the reviewer reads but does not write. The agent authors these over MCP, so the
 * node carries its payload untouched and this only chooses how to draw it — which is why a new
 * block type needs a component here and nothing else.
 */
export function PlanBlockView({ node }: NodeViewProps) {
  const kind = String(node.attrs.kind ?? '') as BlockType
  const payload = (node.attrs.payload ?? {}) as PlanBlock['payload']

  return (
    <NodeViewWrapper as="div" data-plan-block={kind} contentEditable={false}>
      {render(kind, payload)}
    </NodeViewWrapper>
  )
}

function render(kind: BlockType, payload: PlanBlock['payload']) {
  switch (kind) {
    case 'code':
      return <CodeBlock payload={payload as never} />
    case 'diff':
      return <DiffBlock payload={payload as never} />
    case 'file_tree':
      return <FileTreeBlock payload={payload as never} />
    case 'flow_ref':
      return <FlowRefBlock payload={payload as never} />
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
