import { NodeViewWrapper } from '@tiptap/react'

import { Markdown } from '@/components/common/Markdown'
import { usePlanDoc } from '@/editor/PlanDocContext'

export function PlanSummaryView() {
  const { plan } = usePlanDoc()
  if (!plan.summary) return <NodeViewWrapper as="div" className="lm-node group/node" />

  return (
    <NodeViewWrapper as="div" className="lm-node group/node">
      <Markdown className="mt-3 text-[1.0625rem] leading-[1.7] text-ink-2">{plan.summary}</Markdown>
    </NodeViewWrapper>
  )
}
