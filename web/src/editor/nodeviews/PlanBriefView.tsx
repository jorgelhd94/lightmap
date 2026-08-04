import { NodeViewWrapper } from '@tiptap/react'

import { ChangesPanel } from '@/components/plan/ChangesPanel'
import { ReviewBrief } from '@/components/plan/ReviewBrief'
import { usePlanDoc } from '@/editor/PlanDocContext'

/**
 * The derived overview is a node so it sits under the title without splitting the editor in two.
 * Nothing here is authored — that is the whole point of the brief.
 */
export function PlanBriefView() {
  const { plan, jumpToStep } = usePlanDoc()

  return (
    <NodeViewWrapper as="div" className="lm-node group/node" contentEditable={false}>
      <ReviewBrief plan={plan} onJumpToStep={jumpToStep} />
      <ChangesPanel changes={plan.changes ?? []} onJumpToStep={jumpToStep} />
    </NodeViewWrapper>
  )
}
