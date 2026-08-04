import { createContext, use, type ReactNode } from 'react'

export interface PlanEditing {
  /** False on a decided or archived plan, which is read-only by design. */
  enabled: boolean
  pending: boolean
  patchPlan: (patch: { title?: string; summary?: string }) => void
  patchStep: (stepId: string, patch: { title?: string; rationale?: string }) => void
  patchBlock: (blockId: string, payload: unknown) => void
}

const READ_ONLY: PlanEditing = {
  enabled: false,
  pending: false,
  patchPlan: () => {},
  patchStep: () => {},
  patchBlock: () => {},
}

const PlanEditingContext = createContext<PlanEditing>(READ_ONLY)

/** Editing reaches the title, the steps and every block, so the callbacks travel by context. */
export function PlanEditingProvider({
  editing,
  children,
}: {
  editing: PlanEditing
  children: ReactNode
}) {
  return <PlanEditingContext value={editing}>{children}</PlanEditingContext>
}

export function usePlanEditing(): PlanEditing {
  return use(PlanEditingContext)
}
