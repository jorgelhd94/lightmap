import { Handle, Position, type NodeProps } from '@xyflow/react'

import type { FlowNode } from '@/api/types'
import { KIND_META } from '@/lib/flowKind'
import { cn } from '@/lib/utils'

export interface FlowNodeData extends Record<string, unknown> {
  node: FlowNode
  dimmed: boolean
  /** The flow stops here rather than carrying on: a branch, not the spine. */
  terminal: boolean
  onPick: (id: string) => void
}

/**
 * One crossing, drawn as a card. Three lines and never a paragraph: the kind in colour, the label,
 * and the citation — which is the part that makes the box checkable rather than a claim.
 */
export function FlowNodeCard({ data, selected }: NodeProps) {
  const { node, dimmed, terminal, onPick } = data as FlowNodeData
  const meta = KIND_META[node.kind]
  const Icon = meta.icon

  return (
    <button
      type="button"
      onClick={() => onPick(node.id)}
      className={cn(
        'group relative flex w-[268px] items-start gap-2.5 overflow-hidden rounded-xl border bg-surface py-2.5 pl-3.5 pr-3 text-left shadow-e1 transition-all',
        selected ? 'border-brand shadow-e2' : 'border-line hover:border-line-strong',
        // A branch that stops sits back, so the eye follows the path the request actually takes.
        terminal && !selected && 'bg-sunken',
        dimmed && 'opacity-35',
      )}
    >
      {/* The rail is the only place the kind's colour is spent at full strength. */}
      <span className={cn('absolute inset-y-0 left-0 w-1', meta.tint)} aria-hidden />

      <Icon className={cn('mt-0.5 size-4 shrink-0', meta.accent)} aria-hidden />

      <span className="min-w-0 flex-1">
        <span className={cn('block text-2xs font-medium uppercase tracking-wider', meta.accent)}>
          {meta.label}
          {node.service && <span className="ml-1.5 text-ink-3 normal-case">· {node.service}</span>}
        </span>
        <span className="mt-0.5 block truncate text-sm font-medium text-ink">{node.label}</span>
        {node.detail && (
          <span className="mt-0.5 block truncate text-xs text-ink-2">{node.detail}</span>
        )}
        <span className="mt-1 block truncate font-mono text-2xs text-ink-3">
          {node.file}:{node.line}
        </span>
      </span>

      <Handle type="target" position={Position.Top} className="!size-1.5 !border-0 !bg-line-strong" />
      <Handle type="source" position={Position.Bottom} className="!size-1.5 !border-0 !bg-line-strong" />
    </button>
  )
}
