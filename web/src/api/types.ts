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
  | 'list_item'
  | 'quote'
  | 'divider'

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

export interface QuotePayload {
  text: string
}

export type ListMarker = 'bullet' | 'ordered' | 'todo'

/**
 * One item, not one list: consecutive items are drawn as a list, so a reviewer can comment on a
 * single bullet and an ordered item never carries a number that could disagree with its run.
 */
export interface ListItemPayload {
  marker: ListMarker
  text: string
  checked?: boolean
  /** 0 to 5. */
  indent?: number
}

/** A rule between two parts of the document; it carries nothing. */
export type DividerPayload = Record<string, never>

export interface HeadingPayload {
  /** 2, 3 or 4; level 1 is the plan title, which lives outside the document body. */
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

export type FileChange = 'add' | 'modify' | 'delete'

export interface FileTreeEntry {
  path: string
  kind?: 'file' | 'dir'
  note?: string
  /** What happens to the file — what makes the tree a change rather than a listing. */
  change?: FileChange
}

export interface FileTreePayload {
  root?: string
  entries: FileTreeEntry[]
}

interface BlockBase {
  id: string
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
  | (BlockBase & { type: 'list_item'; payload: ListItemPayload })
  | (BlockBase & { type: 'quote'; payload: QuotePayload })
  | (BlockBase & { type: 'divider'; payload: DividerPayload })

export interface PlanComment {
  id: string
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
  | 'block_added'
  | 'block_edited'
  | 'block_removed'
  | 'block_reordered'
  | 'block_retyped'

/** One edit the agent made after the reviewer last decided; the server scopes the list. */
export interface PlanChange {
  id: string
  kind: ChangeKind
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
  blockCount: number
  openQuestions: number
  unresolvedComments: number
  /** Absent when the plan states no risk at all, which must not be read as low. */
  highestRisk?: Risk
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
