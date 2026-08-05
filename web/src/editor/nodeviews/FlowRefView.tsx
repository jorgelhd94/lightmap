import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'
import { Waypoints } from 'lucide-react'

/** A trace through the code map: where it starts, and how far to follow it. */
export function FlowRefView({ node, updateAttributes }: NodeViewProps) {
  const entry = String(node.attrs.entry ?? '')
  const depth = Number(node.attrs.depth ?? 3)

  return (
    <NodeViewWrapper
      as="section"
      data-flow-ref=""
      contentEditable={false}
      className="my-3.5 flex items-center gap-3 rounded-lg border border-line bg-sunken px-4 py-2.5"
    >
      <Waypoints className="size-4 shrink-0 text-flow" aria-hidden />

      <input
        value={entry}
        onChange={(event) => updateAttributes({ entry: event.target.value })}
        placeholder="Entry point, such as POST /payments or HandleFreeze"
        aria-label="Flow entry point"
        className="min-w-0 flex-1 bg-transparent font-mono text-[0.8125rem] text-ink outline-none placeholder:font-sans placeholder:text-ink-3"
      />

      <label className="flex shrink-0 items-center gap-1.5 text-2xs uppercase tracking-wider text-ink-3">
        Depth
        <input
          type="number"
          min={1}
          max={10}
          value={depth}
          // The domain caps it at 10, so the block cannot carry a number the server would refuse.
          onChange={(event) =>
            updateAttributes({ depth: Math.min(10, Math.max(1, Number(event.target.value) || 1)) })
          }
          aria-label="Flow depth"
          className="w-12 rounded border border-line bg-canvas px-1.5 py-0.5 text-center font-mono text-2xs text-ink outline-none focus:border-line-strong"
        />
      </label>
    </NodeViewWrapper>
  )
}
