import { NodeViewContent, NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import type { Risk } from '@/api/types'
import { KindPicker } from '@/editor/nodeviews/KindPicker'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

const LEVELS: Risk[] = ['low', 'med', 'high']
const KINDS = LEVELS.map((level) => ({ value: level, ...RISK_META[level] }))

/** A specific way this goes wrong. The level is a claim the reviewer weighs, so it is a control. */
export function RiskView({ node, updateAttributes }: NodeViewProps) {
  const level = (node.attrs.level ?? 'med') as Risk
  const meta = RISK_META[level] ?? RISK_META.med

  return (
    <NodeViewWrapper
      as="aside"
      data-risk={level}
      className={cn('my-3.5 flex gap-3 rounded-r-lg border-l-3 py-3 pl-3 pr-4', meta.rail, meta.panel)}
    >
      {/* Everything outside NodeViewContent is chrome, and ProseMirror must not try to edit it. */}
      <div contentEditable={false} className="pt-0.5">
        <KindPicker
          kinds={KINDS}
          value={level}
          onChange={(next) => updateAttributes({ level: next })}
          label="Risk level"
        />
      </div>

      <div className="min-w-0 flex-1">
        <div contentEditable={false} className={cn('text-2xs uppercase tracking-wider', meta.text)}>
          {meta.label}
        </div>
        <NodeViewContent />
      </div>
    </NodeViewWrapper>
  )
}
