import { createContext, useContext, useMemo, type ReactNode } from 'react'

import type { Plan, PlanStep } from '@/api/types'

interface PlanDoc {
  plan: Plan
  step: (id: string) => PlanStep | undefined
}

const Context = createContext<PlanDoc | null>(null)

/** ProseMirror mounts the node views, so the plan reaches them by context, not by props. */
export function usePlanDoc(): PlanDoc {
  const value = useContext(Context)
  if (!value) throw new Error('usePlanDoc must be used inside PlanDocProvider')
  return value
}

export function PlanDocProvider({ plan, children }: { plan: Plan; children: ReactNode }) {
  const value = useMemo<PlanDoc>(() => {
    const steps = new Map(plan.steps.map((step) => [step.id, step]))
    return { plan, step: (id) => steps.get(id) }
  }, [plan])

  return <Context.Provider value={value}>{children}</Context.Provider>
}
