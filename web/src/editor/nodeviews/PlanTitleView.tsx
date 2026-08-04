import { NodeViewWrapper } from '@tiptap/react'

import { usePlanDoc } from '@/editor/PlanDocContext'

export function PlanTitleView() {
  const { plan } = usePlanDoc()

  return (
    <NodeViewWrapper as="div" className="lm-node group/node">
      <h1 className="text-[1.875rem] font-semibold leading-[1.2] tracking-[-0.021em] text-ink">
        {plan.title}
      </h1>
    </NodeViewWrapper>
  )
}
