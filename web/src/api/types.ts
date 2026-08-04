export type PlanStatus =
  | 'draft'
  | 'in_review'
  | 'changes_requested'
  | 'approved'
  | 'done'
  | 'rejected'

export type Risk = 'low' | 'med' | 'high'

export type BlockType =
  | 'open_question'
  | 'flow_ref'
  | 'api_contract'
  | 'file_map'
  | 'risk'
  | 'note'
  | 'diagram'
  | 'code'
  | 'diff'
  | 'data_model'
  | 'file_tree'
  | 'callout'
  | 'heading'

export interface OpenQuestionPayload {
  q: string
  options?: string[]
  recommended?: string
  answer?: string
}

export interface FlowRefPayload {
  entry: string
  depth: number
}

export interface ApiParameter {
  name: string
  in?: 'body' | 'query' | 'path' | 'header' | 'cookie'
  type?: string
  required?: boolean
  description?: string
}

export interface ApiResponse {
  status: string
  description?: string
  example?: string
}

export interface ApiContractPayload {
  method: string
  route: string
  summary?: string
  status?: string
  auth?: boolean
  parameters?: ApiParameter[]
  responses?: ApiResponse[]
  request?: string
  response?: string
}

export type CalloutTone = 'info' | 'decision' | 'warning' | 'danger' | 'success'

export interface CalloutPayload {
  tone: CalloutTone
  title?: string
  text: string
}

export interface DataRelation {
  from: string
  to: string
  cardinality: string
  notes?: string
}

export interface FileMapPayload {
  create?: string[]
  modify?: string[]
  delete?: string[]
}

export interface RiskPayload {
  level: Risk
  text: string
}

export interface NotePayload {
  text: string
}

export interface HeadingPayload {
  /** 2 or 3; level 1 is the plan title. */
  level: number
  text: string
}

export interface DiagramPayload {
  kind: 'mermaid'
  source: string
  caption?: string
}

export interface CodeAnnotation {
  line: number
  note: string
}

export interface CodePayload {
  language: string
  filename?: string
  content: string
  annotations?: CodeAnnotation[]
}

export interface DiffPayload {
  filename: string
  patch: string
}

export interface DataModelField {
  name: string
  type: string
  required?: boolean
  pk?: boolean
  fk?: string
  notes?: string
}

export interface DataModelPayload {
  name: string
  fields: DataModelField[]
  relations?: DataRelation[]
  notes?: string
}

export interface FileTreeEntry {
  path: string
  kind?: 'file' | 'dir'
  note?: string
}

export interface FileTreePayload {
  root?: string
  entries: FileTreeEntry[]
}

interface BlockBase {
  id: string
  stepId: string
  position: number
}

export type PlanBlock =
  | (BlockBase & { type: 'open_question'; payload: OpenQuestionPayload })
  | (BlockBase & { type: 'flow_ref'; payload: FlowRefPayload })
  | (BlockBase & { type: 'api_contract'; payload: ApiContractPayload })
  | (BlockBase & { type: 'file_map'; payload: FileMapPayload })
  | (BlockBase & { type: 'risk'; payload: RiskPayload })
  | (BlockBase & { type: 'note'; payload: NotePayload })
  | (BlockBase & { type: 'diagram'; payload: DiagramPayload })
  | (BlockBase & { type: 'code'; payload: CodePayload })
  | (BlockBase & { type: 'diff'; payload: DiffPayload })
  | (BlockBase & { type: 'data_model'; payload: DataModelPayload })
  | (BlockBase & { type: 'file_tree'; payload: FileTreePayload })
  | (BlockBase & { type: 'callout'; payload: CalloutPayload })
  | (BlockBase & { type: 'heading'; payload: HeadingPayload })

export interface PlanStep {
  id: string
  parentIds: string[]
  title: string
  rationale: string
  risk: Risk
  position: number
  refs: string[]
}

export interface PlanComment {
  id: string
  stepId: string
  blockId: string
  anchor: string
  authorId: string
  authorName: string
  body: string
  reply: string
  resolved: boolean
  canEdit: boolean
  createdAt: string
  resolvedAt?: string
  editedAt?: string
}

export type ChangeKind =
  | 'plan_edited'
  | 'step_added'
  | 'step_edited'
  | 'step_removed'
  | 'block_added'
  | 'block_edited'
  | 'block_removed'
  | 'block_moved'
  | 'block_reordered'
  | 'block_retyped'
  | 'step_reordered'

/** One edit the agent made after the reviewer last decided; the server scopes the list. */
export interface PlanChange {
  id: string
  kind: ChangeKind
  stepId?: string
  stepTitle?: string
  blockId?: string
  blockType?: BlockType
  field?: string
  before?: string
  after?: string
  createdAt: string
}

export interface PlanActions {
  canPublish: boolean
  canApprove: boolean
  canRequestChanges: boolean
  canReject: boolean
  canMarkDone: boolean
  canComment: boolean
  canEditBlocks: boolean
  canArchive: boolean
  canUnarchive: boolean
  canDelete: boolean
}

export interface Plan {
  id: string
  sourceId: string
  sourceName: string
  title: string
  summary: string
  /** BCP 47 tag the prose is written in. The UI chrome stays English. */
  language: string
  /** Counts whole-document writes; a save against a stale one is refused with 409. */
  revision: number
  status: PlanStatus
  createdBy: string
  createdByName: string
  agentSession: string
  decidedBy: string
  decidedByName: string
  decidedAt?: string
  createdAt: string
  updatedAt: string
  archivedAt?: string
  steps: PlanStep[]
  blocks: PlanBlock[]
  comments: PlanComment[]
  changes: PlanChange[]
  actions: PlanActions
}

export interface PlanSummary {
  id: string
  sourceId: string
  sourceName: string
  title: string
  status: PlanStatus
  createdBy: string
  createdByName: string
  stepCount: number
  openQuestions: number
  unresolvedComments: number
  highestRisk: Risk
  createdAt: string
  updatedAt: string
  archivedAt?: string
}

export interface Source {
  id: string
  kind: string
  name: string
  location: string
  defaultBranch: string
  indexStatus: string
  lastIndexedAt?: string
}

export interface CurrentUser {
  id: string
  githubLogin: string
  name: string
  avatarUrl: string
}

export type Decision = 'approve' | 'request_changes' | 'reject' | 'done'

export const STATUS_LABELS: Record<PlanStatus, string> = {
  draft: 'Draft',
  in_review: 'In review',
  changes_requested: 'Changes requested',
  approved: 'Approved',
  done: 'Done',
  rejected: 'Rejected',
}

export const RISK_LABELS: Record<Risk, string> = {
  low: 'Low risk',
  med: 'Medium risk',
  high: 'High risk',
}
