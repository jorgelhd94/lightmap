import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  addComment,
  answerQuestion,
  archivePlan,
  decidePlan,
  deleteComment,
  deletePlan,
  editComment,
  fetchCurrentUser,
  fetchPlan,
  fetchPlans,
  fetchSources,
  publishPlan,
  resolveComment,
  savePlanDocument,
  savePlanMarkdown,
  unarchivePlan,
  updateBlock,
  updatePlanDetails,
  updateStep,
  type PlanDetailsPatch,
  type PlanDocumentBody,
  type StepPatch,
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

// The plan cache entry is left to expire: dropping it re-triggers a fetch of a deleted plan.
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

export function useUpdatePlanDetails(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (patch: PlanDetailsPatch) => updatePlanDetails(planId, patch),
    onSuccess: invalidate,
  })
}

export function useUpdateStep(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: ({ stepId, patch }: { stepId: string; patch: StepPatch }) =>
      updateStep(planId, stepId, patch),
    onSuccess: invalidate,
  })
}

export function useSavePlanDocument(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (body: PlanDocumentBody) => savePlanDocument(planId, body),
    onSuccess: invalidate,
  })
}

export function useSavePlanMarkdown(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (markdown: string) => savePlanMarkdown(planId, markdown),
    onSuccess: invalidate,
  })
}

export function useEditComment(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: ({ commentId, body }: { commentId: string; body: string }) =>
      editComment(commentId, body),
    onSuccess: invalidate,
  })
}

export function useDeleteComment(planId: string) {
  const invalidate = useInvalidatePlan(planId)
  return useMutation({
    mutationFn: (commentId: string) => deleteComment(commentId),
    onSuccess: invalidate,
  })
}
