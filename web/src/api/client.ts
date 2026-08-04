import type {
  BlockType,
  CurrentUser,
  Decision,
  Plan,
  PlanComment,
  PlanStatus,
  PlanSummary,
  Risk,
  Source,
} from './types'

export class ApiError extends Error {
  readonly status: number
  readonly fields: { field: string; message: string }[]

  constructor(status: number, message: string, fields: { field: string; message: string }[] = []) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.fields = fields
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`/api${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  })

  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new ApiError(
      response.status,
      body?.error ?? `request failed with ${response.status}`,
      body?.fields ?? [],
    )
  }

  if (response.status === 204) {
    return undefined as T
  }
  return (await response.json()) as T
}

export interface PlanListParams {
  status?: PlanStatus[]
  source?: string
  q?: string
  archived?: boolean
}

export function fetchPlans(params: PlanListParams = {}): Promise<PlanSummary[]> {
  const search = new URLSearchParams()
  if (params.status?.length) search.set('status', params.status.join(','))
  if (params.source) search.set('source', params.source)
  if (params.q) search.set('q', params.q)
  if (params.archived) search.set('archived', 'true')

  const query = search.toString()
  return request<PlanSummary[]>(`/plans${query ? `?${query}` : ''}`)
}

export function fetchPlan(planId: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}`)
}

export function fetchSources(): Promise<Source[]> {
  return request<Source[]>('/sources')
}

export function fetchCurrentUser(): Promise<CurrentUser> {
  return request<CurrentUser>('/me')
}

export function decidePlan(planId: string, decision: Decision): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/decision`, {
    method: 'POST',
    body: JSON.stringify({ decision }),
  })
}

export function publishPlan(planId: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/publish`, { method: 'POST' })
}

export function archivePlan(planId: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/archive`, { method: 'POST' })
}

export function unarchivePlan(planId: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/unarchive`, { method: 'POST' })
}

export function deletePlan(planId: string): Promise<void> {
  return request<void>(`/plans/${planId}`, { method: 'DELETE' })
}

export interface NewComment {
  stepId?: string
  blockId?: string
  body: string
}

export function addComment(planId: string, comment: NewComment): Promise<PlanComment> {
  return request<PlanComment>(`/plans/${planId}/comments`, {
    method: 'POST',
    body: JSON.stringify({
      stepId: comment.stepId ?? '',
      blockId: comment.blockId ?? '',
      body: comment.body,
    }),
  })
}

export function answerQuestion(planId: string, blockId: string, answer: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/blocks/${blockId}/answer`, {
    method: 'POST',
    body: JSON.stringify({ answer }),
  })
}

export function updateBlock(planId: string, blockId: string, payload: unknown): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/blocks/${blockId}`, {
    method: 'PATCH',
    body: JSON.stringify({ payload }),
  })
}

export function resolveComment(commentId: string, reply: string): Promise<PlanComment> {
  return request<PlanComment>(`/comments/${commentId}/resolve`, {
    method: 'POST',
    body: JSON.stringify({ reply }),
  })
}

export function editComment(commentId: string, body: string): Promise<PlanComment> {
  return request<PlanComment>(`/comments/${commentId}`, {
    method: 'PATCH',
    body: JSON.stringify({ body }),
  })
}

export function deleteComment(commentId: string): Promise<void> {
  return request<void>(`/comments/${commentId}`, { method: 'DELETE' })
}

export interface PlanDetailsPatch {
  title?: string
  summary?: string
}

export function updatePlanDetails(planId: string, patch: PlanDetailsPatch): Promise<Plan> {
  return request<Plan>(`/plans/${planId}`, { method: 'PATCH', body: JSON.stringify(patch) })
}

export interface StepPatch {
  title?: string
  rationale?: string
  risk?: string
  refs?: string[]
}

export function updateStep(planId: string, stepId: string, patch: StepPatch): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/steps/${stepId}`, { method: 'PATCH', body: JSON.stringify(patch) })
}

export interface DocumentNode {
  kind: 'step' | 'block'
  /** Empty on a block the editor just created; the server mints it. */
  id: string
  type?: BlockType
  payload?: unknown
  title?: string
  rationale?: string
  risk?: Risk
  refs?: string[]
  parents?: string[]
}

export interface PlanDocumentBody {
  revision: number
  title: string
  summary: string
  language: string
  nodes: DocumentNode[]
}

export function savePlanDocument(planId: string, body: PlanDocumentBody): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/document`, {
    method: 'PUT',
    body: JSON.stringify(body),
  })
}

export function savePlanMarkdown(planId: string, markdown: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}/markdown`, {
    method: 'PUT',
    body: JSON.stringify({ markdown }),
  })
}

export async function fetchPlanMarkdown(planId: string): Promise<string> {
  const response = await fetch(`/api/plans/${planId}/markdown`)
  if (!response.ok) {
    throw new ApiError(response.status, `could not render the plan as markdown`)
  }
  return response.text()
}
