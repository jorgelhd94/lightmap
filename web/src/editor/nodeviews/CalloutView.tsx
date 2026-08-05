import { NodeViewContent, NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { CalloutTone } from '@/api/types'
import { KindPicker } from '@/editor/nodeviews/KindPicker'
import { CALLOUT_TONES, TONE_META } from '@/lib/callout'
import { cn } from '@/lib/utils'

const KINDS = CALLOUT_TONES.map((tone) => ({ value: tone, ...TONE_META[tone] }))

/** One thing the reviewer must not miss: a tone, an optional title, and the line that says it. */
export function CalloutView({ node, updateAttributes, editor }: NodeViewProps) {
  const tone = (node.attrs.tone ?? 'info') as CalloutTone
  const meta = TONE_META[tone] ?? TONE_META.info
  const title = String(node.attrs.title ?? '')

  return (
    <NodeViewWrapper
      as="aside"
      data-callout={tone}
      className={cn('my-3.5 flex gap-3 rounded-r-lg border-l-3 py-3 pl-3 pr-4', meta.rail, meta.panel)}
    >
      {/* Everything outside NodeViewContent is chrome, and ProseMirror must not try to edit it. */}
      <div contentEditable={false} className="pt-0.5">
        <KindPicker
          kinds={KINDS}
          value={tone}
          onChange={(next) => updateAttributes({ tone: next })}
          label="Callout tone"
        />
      </div>

      <div className="min-w-0 flex-1">
        <div contentEditable={false}>
          <input
            value={title}
            disabled={!editor.isEditable}
            onChange={(event) => updateAttributes({ title: event.target.value })}
            placeholder="Title"
            aria-label="Callout title"
            className={cn(
              'w-full bg-transparent text-doc font-semibold outline-none placeholder:font-normal placeholder:text-ink-3',
              meta.text,
            )}
          />
        </div>
        <NodeViewContent />
      </div>
    </NodeViewWrapper>
  )
}
