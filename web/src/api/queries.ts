import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  addComment,
  archivePlan,
  createProject,
  decidePlan,
  deleteComment,
  deletePlan,
  deleteProject,
  editComment,
  fetchCurrentUser,
  fetchPlan,
  fetchPlans,
  fetchProjects,
  publishPlan,
  resolveComment,
  savePlanDocument,
  savePlanMarkdown,
  unarchivePlan,
  updateBlock,
  updatePlanDetails,
  updateProject,
  type PlanDetailsPatch,
  type PlanDocumentBody,
  type NewComment,
  type PlanListParams,
  type ProjectDraft,
} from './client'
import type { Decision } from './types'

export const queryKeys = {
  plans: (params: PlanListParams) => ['plans', params] as const,
  plan: (planId: string) => ['plan', planId] as const,
  projects: ['projects'] as const,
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

export function useProjects() {
  return useQuery({ queryKey: queryKeys.projects, queryFn: fetchProjects })
}

/** Plans carry their project name, so a rename has to reach the lists as well as the switcher. */
function useInvalidateProjects() {
  const client = useQueryClient()
  return () => {
    void client.invalidateQueries({ queryKey: queryKeys.projects })
    void client.invalidateQueries({ queryKey: ['plans'] })
  }
}

export function useCreateProject() {
  const invalidate = useInvalidateProjects()
  return useMutation({ mutationFn: (draft: ProjectDraft) => createProject(draft), onSuccess: invalidate })
}

export function useUpdateProject() {
  const invalidate = useInvalidateProjects()
  return useMutation({
    mutationFn: ({ id, draft }: { id: string; draft: ProjectDraft }) => updateProject(id, draft),
    onSuccess: invalidate,
  })
}

export function useDeleteProject() {
  const invalidate = useInvalidateProjects()
  return useMutation({ mutationFn: (id: string) => deleteProject(id), onSuccess: invalidate })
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
