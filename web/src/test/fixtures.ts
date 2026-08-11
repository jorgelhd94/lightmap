import type { Plan, PlanBlock } from '@/api/types'

let seq = 0
const id = () => `b-${(seq += 1)}`

export function block<T extends PlanBlock['type']>(
  type: T,
  payload: Extract<PlanBlock, { type: T }>['payload'],
): PlanBlock {
  return { id: id(), type, payload, position: seq } as PlanBlock
}

/** One of every block type, which is the only fixture that proves nothing is lost on a round trip. */
export function everyBlockType(): PlanBlock[] {
  return [
    block('heading', { level: 2, text: 'Contexto' }),
    block('note', { text: 'El caso es **smurfing** y `InactiveAccountState` es todo o nada.' }),
    block('quote', { text: 'Una cita\ncon dos lineas.' }),
    block('list_item', { marker: 'bullet', text: 'Primero' }),
    block('list_item', { marker: 'bullet', text: 'Segundo', indent: 1 }),
    block('list_item', { marker: 'ordered', text: 'Uno' }),
    block('list_item', { marker: 'todo', text: 'Hecho', checked: true }),
    block('callout', { tone: 'danger', title: 'Pierde dinero', text: 'Un `DROP COLUMN` lo destruye.' }),
    block('callout', { tone: 'info', text: 'Sin titulo.' }),
    block('divider', {}),
    block('code', { language: 'go', content: 'func main() {}\n' }),
    block('diff', { filename: 'main.go', patch: '@@ -1 +1 @@\n-a\n+b\n' }),
    block('diagram', { kind: 'mermaid', source: 'flowchart TD\n  A --> B', caption: 'Un flujo' }),
    block('file_tree', {
      entries: [
        { path: 'internal/a.go', change: 'add' },
        { path: 'internal/b.go', change: 'modify' },
        { path: 'internal/c.go', change: 'delete' },
        { path: 'internal/', kind: 'dir' },
      ],
    }),
    block('api_contract', { method: 'POST', route: '/api/v1/frozen-amounts', status: '201' }),
    block('data_model', { name: 'account_frozen_amounts', fields: [{ name: 'id', type: 'serial', pk: true }] }),
    block('open_question', { questions: [{ q: 'Una?' }, { q: 'Dos?' }] }),
  ]
}

export function planWith(blocks: PlanBlock[]): Plan {
  return {
    id: 'p-1',
    projectId: 'prj-1',
    projectName: 'ledger',
    title: 'CORE-1493',
    summary: 'Un resumen.',
    language: 'es',
    revision: 7,
    status: 'in_review',
    createdBy: 'guest',
    createdByName: 'Guest',
    agentSession: '',
    decidedBy: '',
    decidedByName: '',
    createdAt: '2026-08-03T10:00:00Z',
    updatedAt: '2026-08-03T10:00:00Z',
    blocks,
    comments: [],
    changes: [],
    actions: {
      canPublish: false,
      canApprove: true,
      canRequestChanges: true,
      canReject: true,
      canMarkDone: false,
      canComment: true,
      canEditBlocks: true,
      canArchive: true,
      canUnarchive: false,
      canDelete: false,
    },
  } as Plan
}
