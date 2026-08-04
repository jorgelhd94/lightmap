import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import { ProseField } from '@/components/plan/ProseField'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

// The domain enforces these; the fields stop at them so a save never fails on length.
const MAX_TITLE = 80
const MAX_RATIONALE = 280

/**
 * Editing writes to the node's attributes, which the document save already carries — so a step
 * and a paragraph go through exactly one writer.
 */
export function StepMarkerView({ node, updateAttributes, editor }: NodeViewProps) {
  const ordinal = Number(node.attrs.ordinal ?? 1)
  const editable = editor.isEditable
  const risk = RISK_META[(node.attrs.risk as 'low' | 'med' | 'high') ?? 'low']
  const refs = (node.attrs.refs ?? []) as string[]

  return (
    <NodeViewWrapper
      as="section"
      id={`step-${node.attrs.stepId}`}
      contentEditable={false}
      className="mt-14 scroll-mt-6 border-t border-line pt-6"
    >
      <div className="flex items-start gap-2">
        <span className="tabular mt-0.5 shrink-0 text-[1.375rem] font-semibold text-ink-3">
          {ordinal}.
        </span>
        <ProseField
          value={String(node.attrs.title ?? '')}
          editable={editable}
          placeholder="What this step does"
          maxLength={MAX_TITLE}
          className="text-[1.375rem] font-semibold leading-snug text-ink"
          onSave={(title) => title && updateAttributes({ title })}
        />
      </div>

      {(node.attrs.risk !== 'low' || refs.length > 0) && (
        <p className="mt-1.5 flex flex-wrap items-center gap-x-2 text-2xs text-ink-3">
          {node.attrs.risk !== 'low' && (
            <span className={cn('uppercase tracking-wide', risk.text)}>{risk.label}</span>
          )}
          {refs.map((ref) => (
            <span key={ref} className="font-mono">
              {ref}
            </span>
          ))}
        </p>
      )}

      <ProseField
        value={String(node.attrs.rationale ?? '')}
        editable={editable}
        placeholder="Why this step exists"
        maxLength={MAX_RATIONALE}
        className="mt-1.5 text-sm leading-relaxed text-ink-2"
        onSave={(rationale) => updateAttributes({ rationale })}
      />
    </NodeViewWrapper>
  )
}
