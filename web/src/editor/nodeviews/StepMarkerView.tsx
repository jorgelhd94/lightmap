import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'

import { usePlanDoc } from '@/editor/PlanDocContext'

/** Read-only for now. It exists because the blocks below it belong to it. */
export function StepMarkerView({ node }: NodeViewProps) {
  const stepId = String(node.attrs.stepId ?? '')
  const ordinal = Number(node.attrs.ordinal ?? 1)
  const step = usePlanDoc().step(stepId)
  if (!step) return <NodeViewWrapper as="div" />

  return (
    <NodeViewWrapper
      as="section"
      id={`step-${stepId}`}
      contentEditable={false}
      className="mt-14 scroll-mt-6 border-t border-line pt-6 select-none"
    >
      <h2 className="text-[1.375rem] font-semibold leading-snug text-ink">
        <span className="tabular mr-2 text-ink-3">{ordinal}.</span>
        {step.title}
      </h2>
      {step.rationale && <p className="mt-1.5 text-sm text-ink-2">{step.rationale}</p>}
    </NodeViewWrapper>
  )
}
