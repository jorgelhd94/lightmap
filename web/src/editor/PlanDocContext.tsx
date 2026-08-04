import { createContext, useContext, useMemo, type ReactNode } from 'react'

import type { Plan, PlanBlock, PlanComment, PlanStep } from '@/api/types'
import type { CommentAnchor } from '@/components/comments/anchor'
import { changedBlockIds, changedStepIds } from '@/lib/changes'

interface PlanDoc {
  plan: Plan
  pending: boolean
  block: (id: string) => PlanBlock | undefined
  step: (id: string) => PlanStep | undefined
  commentsFor: (anchor: { stepId?: string; blockId?: string }) => PlanComment[]
  isChangedBlock: (id: string) => boolean
  isChangedStep: (id: string) => boolean
  onComment: (anchor: CommentAnchor) => void
  onAnswer: (blockId: string, answer: string) => void
  jumpToStep: (stepId: string) => void
  editable: boolean
}

const Context = createContext<PlanDoc | null>(null)

/** The node views are mounted by ProseMirror, so the plan reaches them by context, not by props. */
export function usePlanDoc(): PlanDoc {
  const value = useContext(Context)
  if (!value) throw new Error('usePlanDoc must be used inside PlanDocProvider')
  return value
}

interface ProviderProps {
  plan: Plan
  pending: boolean
  onComment: (anchor: CommentAnchor) => void
  onAnswer: (blockId: string, answer: string) => void
  jumpToStep: (stepId: string) => void
  editable: boolean
  children: ReactNode
}

export function PlanDocProvider({
  plan,
  pending,
  onComment,
  onAnswer,
  jumpToStep,
  editable,
  children,
}: ProviderProps) {
  const value = useMemo<PlanDoc>(() => {
    const blocks = new Map(plan.blocks.map((block) => [block.id, block]))
    const steps = new Map(plan.steps.map((step) => [step.id, step]))
    const changes = plan.changes ?? []
    const touchedBlocks = changedBlockIds(changes)
    const touchedSteps = changedStepIds(changes)

    return {
      plan,
      pending,
      block: (id) => blocks.get(id),
      step: (id) => steps.get(id),
      commentsFor: ({ stepId, blockId }) =>
        plan.comments.filter((comment) =>
          blockId ? comment.blockId === blockId : comment.stepId === stepId && !comment.blockId,
        ),
      isChangedBlock: (id) => touchedBlocks.has(id),
      isChangedStep: (id) => touchedSteps.has(id),
      onComment,
      onAnswer,
      jumpToStep,
      editable,
    }
  }, [plan, pending, onComment, onAnswer, jumpToStep, editable])

  return <Context.Provider value={value}>{children}</Context.Provider>
}
