import { Handle, Position, type NodeProps } from '@xyflow/react'
import { TriangleAlert } from 'lucide-react'

import type { ProcessState } from '@/api/types'
import { STATE_META } from '@/lib/stateKind'
import { cn } from '@/lib/utils'

export interface StateCardData extends Record<string, unknown> {
  state: ProcessState
  /** Nothing can leave it and it is not an ending: an order in here is never heard from again. */
  stuck: boolean
  onPick: (key: string) => void
}

export function StateCard({ data, selected }: NodeProps) {
  const { state, stuck, onPick } = data as StateCardData
  const meta = STATE_META[state.kind]
  const Icon = meta.icon

  return (
    <button
      type="button"
      onClick={() => onPick(state.key)}
      className={cn(
        'flex w-[212px] items-start gap-2.5 rounded-xl border-2 bg-surface px-3 py-2.5 text-left shadow-e1 transition-colors',
        selected ? 'border-brand' : meta.ring,
        stuck && !selected && 'border-danger',
      )}
    >
      <Icon className={cn('mt-0.5 size-4 shrink-0', meta.accent)} aria-hidden />
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-1.5">
          <span className="truncate text-sm font-semibold text-ink">{state.name}</span>
          {stuck && <TriangleAlert className="size-3.5 shrink-0 text-danger" aria-hidden />}
        </span>
        {state.detail && (
          <span className="mt-0.5 block truncate text-2xs text-ink-2">{state.detail}</span>
        )}
        <span className="mt-1 block truncate font-mono text-2xs text-ink-3">
          {state.file}:{state.line}
        </span>
      </span>

      <Handle type="target" position={Position.Top} className="!size-1.5 !border-0 !bg-line-strong" />
      <Handle type="source" position={Position.Bottom} className="!size-1.5 !border-0 !bg-line-strong" />
    </button>
  )
}
