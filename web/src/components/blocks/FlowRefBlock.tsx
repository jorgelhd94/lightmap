import { Waypoints } from 'lucide-react'

import type { FlowRefPayload } from '@/api/types'

export function FlowRefBlock({ payload }: { payload: FlowRefPayload }) {
  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2 rounded-lg border border-flow/25 bg-flow-soft/50 px-3 py-2">
        <Waypoints className="size-4 shrink-0 text-flow" aria-hidden />
        <span className="min-w-0 flex-1 truncate font-mono text-sm text-ink">{payload.entry}</span>
        <span className="shrink-0 rounded bg-flow-soft px-1.5 py-0.5 text-2xs text-flow">
          depth {payload.depth}
        </span>
      </div>

      <p className="text-2xs text-ink-3">
        The call graph arrives with the code map; for now this records which flow the step touches.
      </p>
    </div>
  )
}
