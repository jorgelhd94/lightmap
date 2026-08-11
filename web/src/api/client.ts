import type {
  BlockType,
  Flow,
  FlowSummary,
  Process,
  ProcessSummary,
  CurrentUser,
  Decision,
  Plan,
  PlanComment,
  PlanStatus,
  PlanSummary,
  Project,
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

/** A plan that is gone is an expected answer, not a failure — the caller offers a way back. */
export function isNotFound(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404
}

export interface PlanListParams {
  status?: PlanStatus[]
  project?: string
  q?: string
  archived?: boolean
}

/** One page of the queue and how long the queue is, so the list can say what it is not showing. */
export interface PlanPage {
  items: PlanSummary[]
  total: number
}

/** The shape of the queue, counted by the server rather than by whatever page happened to load. */
export interface PlanCounts {
  byStatus: Partial<Record<PlanStatus, number>>
  byProject: Record<string, number>
  archived: number
  openQuestions: number
  unresolvedComments: number
}

export const PLANS_PER_PAGE = 50

export function fetchPlans(params: PlanListParams = {}, offset = 0): Promise<PlanPage> {
  const search = new URLSearchParams()
  if (params.status?.length) search.set('status', params.status.join(','))
  if (params.project) search.set("project", params.project)
  if (params.q) search.set('q', params.q)
  if (params.archived) search.set('archived', 'true')
  search.set('limit', String(PLANS_PER_PAGE))
  if (offset) search.set('offset', String(offset))

  return request<PlanPage>(`/plans?${search.toString()}`)
}

export function fetchPlanCounts(project: string): Promise<PlanCounts> {
  return request<PlanCounts>(`/plans/counts${project ? `?project=${project}` : ''}`)
}

export function fetchPlan(planId: string): Promise<Plan> {
  return request<Plan>(`/plans/${planId}`)
}

export function fetchProjects(): Promise<Project[]> {
  return request<Project[]>('/projects')
}

export interface ProjectDraft {
  name: string
  description: string
  repo: string
}

export function createProject(draft: ProjectDraft): Promise<Project> {
  return request<Project>('/projects', { method: 'POST', body: JSON.stringify(draft) })
}

export function updateProject(id: string, draft: ProjectDraft): Promise<Project> {
  return request<Project>(`/projects/${id}`, { method: 'PATCH', body: JSON.stringify(draft) })
}

export function deleteProject(id: string): Promise<void> {
  return request<void>(`/projects/${id}`, { method: 'DELETE' })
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
  blockId?: string
  body: string
}

export function addComment(planId: string, comment: NewComment): Promise<PlanComment> {
  return request<PlanComment>(`/plans/${planId}/comments`, {
    method: 'POST',
    body: JSON.stringify({ blockId: comment.blockId ?? '', body: comment.body }),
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

export interface DocumentBlock {
  /** Empty on a block the editor just created; the server mints it. */
  id: string
  type: BlockType
  payload: unknown
}

export interface PlanDocumentBody {
  revision: number
  title: string
  summary: string
  language: string
  blocks: DocumentBlock[]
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

export function fetchFlows(project: string): Promise<FlowSummary[]> {
  return request<FlowSummary[]>(`/flows${project ? `?project=${project}` : ''}`)
}

export function fetchFlow(flowId: string): Promise<Flow> {
  return request<Flow>(`/flows/${flowId}`)
}

export function fetchProcesses(project: string): Promise<ProcessSummary[]> {
  return request<ProcessSummary[]>(`/processes${project ? `?project=${project}` : ''}`)
}

export function fetchProcess(processId: string): Promise<Process> {
  return request<Process>(`/processes/${processId}`)
}
