import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  addComment,
  answerQuestion,
  archivePlan,
  decidePlan,
  deletePlan,
  fetchCurrentUser,
  fetchPlan,
  fetchPlans,
  fetchSources,
  publishPlan,
  resolveComment,
  unarchivePlan,
  updateBlock,
  type NewComment,
  type PlanListParams,
} from './client'
import type { Decision } from './types'

export const queryKeys = {
  plans: (params: PlanListParams) => ['plans', params] as const,
  plan: (planId: string) => ['plan', planId] as const,
  sources: ['sources'] as const,
  me: ['me'] as const,
}

export function usePlans(params: PlanListParams) {
  return useQuery({
    queryKey: queryKeys.plans(params),
    queryFn: () => fetchPlans(params),
  })
}

export function usePlan(planId: string) {
  return useQuery({
    queryKey: queryKeys.plan(planId),
    queryFn: () => fetchPlan(planId),
    enabled: planId.length > 0,
  })
}

export function useSources() {
  return useQuery({ queryKey: queryKeys.sources, queryFn: fetchSources })
}

export function useCurrentUser() {
  return useQuery({ queryKey: queryKeys.me, queryFn: fetchCurrentUser })
}

// Every mutation refreshes the plan and the list: status, counters and the
// available actions all move together, and the server is the one that decides them.
function useInvalidatePlan(planId: string) {
  const client = useQueryClient()
  return () => {
    void client.invalidateQueries({ queryKey: queryKeys.plan(planId) })
    void client.invalidateQueries({ queryKey: ['plans'] })
  }
}

export function useDecidePlan(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (decision: Decision) => decidePlan(planId, decision),
    onSuccess: invalidate,
  })
}

export function usePublishPlan(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: () => publishPlan(planId),
    onSuccess: invalidate,
  })
}

export function useArchivePlan(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: () => archivePlan(planId),
    onSuccess: invalidate,
  })
}

export function useUnarchivePlan(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: () => unarchivePlan(planId),
    onSuccess: invalidate,
  })
}

/**
 * Only the lists are refreshed. The deleted plan's own cache entry is left to
 * expire: dropping it while the detail view is still mounted makes that view
 * refetch a plan the server no longer has, which is a guaranteed 404.
 */
export function useDeletePlan(planId: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: () => deletePlan(planId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: ['plans'] })
    },
  })
}

export function useAddComment(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (comment: NewComment) => addComment(planId, comment),
    onSuccess: invalidate,
  })
}

export function useAnswerQuestion(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: ({ blockId, answer }: { blockId: string; answer: string }) =>
      answerQuestion(planId, blockId, answer),
    onSuccess: invalidate,
  })
}

export function useUpdateBlock(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: ({ blockId, payload }: { blockId: string; payload: unknown }) =>
      updateBlock(planId, blockId, payload),
    onSuccess: invalidate,
  })
}

export function useResolveComment(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: ({ commentId, reply }: { commentId: string; reply: string }) =>
      resolveComment(commentId, reply),
    onSuccess: invalidate,
  })
}
