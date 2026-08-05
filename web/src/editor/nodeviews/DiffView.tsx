import { NodeViewContent, NodeViewWrapper, type NodeViewProps } from '@tiptap/react'
import { FileDiff } from 'lucide-react'

/** The change itself, in unified diff. The filename is a field; the patch is text you edit. */
export function DiffView({ node, updateAttributes, editor }: NodeViewProps) {
  return (
    <NodeViewWrapper
      as="section"
      data-diff=""
      className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken"
    >
      <div
        contentEditable={false}
        className="flex items-center gap-2 border-b border-line px-4 py-2"
      >
        <FileDiff className="size-3.5 shrink-0 text-ink-3" aria-hidden />
        <input
          value={String(node.attrs.filename ?? '')}
          disabled={!editor.isEditable}
          onChange={(event) => updateAttributes({ filename: event.target.value })}
          placeholder="path/to/file.go"
          aria-label="Diff filename"
          className="min-w-0 flex-1 bg-transparent font-mono text-2xs text-ink-2 outline-none placeholder:font-sans placeholder:text-ink-3"
        />
      </div>

      <NodeViewContent className="lm-patch block overflow-x-auto px-4 py-3" />
    </NodeViewWrapper>
  )
}
