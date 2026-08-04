import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

const LABELS: Record<string, string> = {
  callout: 'Callout',
  risk: 'Risk',
  open_question: 'Open question',
  code: 'Code',
  diff: 'Diff',
  diagram: 'Diagram',
  data_model: 'Data model',
  api_contract: 'Endpoint',
  file_tree: 'File tree',
  file_map: 'File map',
  flow_ref: 'Flow',
}

/**
 * A block kind that has no editor yet. It is shown, never touched, and written back exactly as it
 * came — the save replaces the whole document, so a missing block is a deleted block.
 */
export function PendingBlockView({ node }: NodeViewProps) {
  const kind = String(node.attrs.kind ?? '')

  return (
    <NodeViewWrapper
      as="div"
      contentEditable={false}
      className="my-3 flex items-center gap-2 rounded-md border border-dashed border-line px-3 py-2 select-none"
    >
      <span className="text-2xs uppercase tracking-wider text-ink-3">
        {LABELS[kind] ?? kind}
      </span>
      <span className="text-2xs text-ink-3">— not editable yet, preserved on save</span>
    </NodeViewWrapper>
  )
}
