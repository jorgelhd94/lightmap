import type { Plan } from '@/api/types'
import { BLOCK_META } from '@/lib/blockMeta'

export type CommentAnchor =
  | { kind: 'plan' }
  | { kind: 'step'; stepId: string }
  | { kind: 'block'; blockId: string }

export interface AnchorDescription {
  /** What the comment attaches to, in reviewer language. */
  label: string
  /** The line of the plan it points at, when there is one. */
  detail?: string
}

export function describeAnchor(plan: Plan, anchor: CommentAnchor): AnchorDescription {
  if (anchor.kind === 'plan') {
    return { label: 'The whole plan', detail: plan.title }
  }

  if (anchor.kind === 'step') {
    const step = plan.steps.find((candidate) => candidate.id === anchor.stepId)
    return { label: step ? `Step ${step.position + 1}` : "Step", detail: step?.title }
  }

  const block = plan.blocks.find((candidate) => candidate.id === anchor.blockId)
  if (!block) return { label: 'This block' }

  const label = BLOCK_META[block.type].label
  const step = plan.steps.find((candidate) => candidate.id === block.stepId)
  return { label, detail: step ? `Step ${step.position + 1} · ${step.title}` : plan.title }
}

/** The payload the API expects: a block comment carries its step for free. */
export function anchorToComment(plan: Plan, anchor: CommentAnchor, body: string) {
  switch (anchor.kind) {
    case 'step':
      return { stepId: anchor.stepId, body }
    case 'block':
      return {
        blockId: anchor.blockId,
        stepId: plan.blocks.find((block) => block.id === anchor.blockId)?.stepId ?? '',
        body,
      }
    default:
      return { body }
  }
}
