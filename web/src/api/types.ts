export type PlanStatus =
  | 'draft'
  | 'in_review'
  | 'changes_requested'
  | 'approved'
  | 'done'
  | 'rejected'

export type BlockType =
  | 'open_question'
  | 'api_contract'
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

export interface PlanQuestion {
  q: string
  options?: string[]
  recommended?: string
  /** Whether more than one option may be picked. Meaningless without options. */
  multi?: boolean
  /** The options the reviewer picked, kept apart from the words they wrote. */
  chosen?: string[]
  answer?: string
}

/** One block is a set: everything the reviewer must decide about one part, in one place. */
export interface OpenQuestionPayload {
  questions: PlanQuestion[]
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
  | (BlockBase & { type: 'api_contract'; payload: ApiContractPayload })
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
  /** The anchored block changed after this was written — derived, never stored. */
  outdated: boolean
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
  projectId: string
  projectName: string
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
  projectId: string
  projectName: string
  title: string
  status: PlanStatus
  createdBy: string
  createdByName: string
  blockCount: number
  openQuestions: number
  unresolvedComments: number
  /** The loudest warning or danger callout, if the plan has one. Absent is not 'quiet'. */
  alert?: CalloutTone
  createdAt: string
  updatedAt: string
  archivedAt?: string
}

/** What plans are filed under. Repo is what lets an agent recognise the project it is standing in. */
export interface Project {
  id: string
  name: string
  description: string
  repo: string
  createdAt: string
  updatedAt: string
}

/** The one identity in the product; there is no authentication anywhere. */
export interface CurrentUser {
  id: string
  name: string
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


export type FlowNodeKind =
  | 'entry'
  | 'guard'
  | 'step'
  | 'decision'
  | 'write'
  | 'enqueue'
  | 'external'
  | 'callback'
  | 'exit'

export interface FlowNode {
  id: string
  kind: FlowNodeKind
  label: string
  detail?: string
  /** The citation. A node without one never leaves the domain. */
  file: string
  symbol?: string
  line: number
  service?: string
}

export interface FlowEdge {
  from: string
  to: string
  label?: string
  /** A queue hop is not a call, and is drawn detached because nothing calls across it. */
  kind: 'call' | 'queue'
}

export interface Flow {
  id: string
  projectId: string
  projectName: string
  processId: string
  key: string
  name: string
  entry: string
  summary?: string
  /** What the trace did not follow. The domain refuses an empty one. */
  gaps: string
  commit?: string
  crosses: string[]
  /** What the most recent re-recording moved. Empty on a flow recorded once. */
  changes: TraceChange[]
  nodes: FlowNode[]
  edges: FlowEdge[]
  createdAt: string
  updatedAt: string
}

export interface FlowSummary {
  id: string
  projectId: string
  /** The lifecycle it belongs to, empty when the path stands alone. */
  processId: string
  key: string
  name: string
  entry: string
  nodeCount: number
  updatedAt: string
}

export type StateKind = 'initial' | 'active' | 'waiting' | 'success' | 'failure'

export interface ProcessState {
  id: string
  key: string
  name: string
  kind: StateKind
  detail?: string
  file: string
  symbol?: string
  line: number
}

export interface ProcessTransition {
  from: string
  to: string
  /** What causes the move, as the system names it. */
  trigger: string
  detail?: string
  /** Key of the flow that carries it out, and its id once that flow is traced. */
  flow?: string
  flowId?: string
  file: string
  symbol?: string
  line: number
  /** Nothing emits the trigger, so the move is drawn and marked as impossible. */
  unwired: boolean
}

export interface Process {
  id: string
  projectId: string
  projectName: string
  name: string
  entity: string
  summary?: string
  commit?: string
  states: ProcessState[]
  transitions: ProcessTransition[]
  /** Keys of the states nothing can leave that are not endings — derived, never stored. */
  stuck: string[]
  changes: TraceChange[]
  createdAt: string
  updatedAt: string
}

export interface ProcessSummary {
  id: string
  projectId: string
  name: string
  entity: string
  stateCount: number
  flowCount: number
  updatedAt: string
}

export type TraceChangeKind =
  | 'added'
  | 'removed'
  | 'retyped'
  | 'relabelled'
  | 'moved'
  | 'linked'
  | 'unlinked'
  | 'unwired'
  | 'wired'

/** One difference between the current recording and the one it replaced. */
export interface TraceChange {
  kind: TraceChangeKind
  /** The author's key for the node, state or transition it is about. */
  ref: string
  label: string
  before?: string
  after?: string
  /** About the shape of the thing rather than its wording. A citation that shifted is not. */
  structural: boolean
}
