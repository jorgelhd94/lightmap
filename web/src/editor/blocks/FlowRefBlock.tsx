import { Waypoints } from 'lucide-react'

import type { FlowRefPayload } from '@/api/types'

/**
 * An anchor into the code map. Placeholder on purpose: visual-plan has nothing like it, so this
 * waits on a reference from the owner — and on the indexer, which is what would make it a link.
 */
export function FlowRefBlock({ payload }: { payload: FlowRefPayload }) {
  return (
    <section className="my-3.5 flex items-center gap-2.5 rounded-lg border border-line bg-sunken px-3 py-2">
      <Waypoints className="size-3.5 shrink-0 text-flow" aria-hidden />
      <span className="min-w-0 flex-1 truncate font-mono text-[0.8125rem] text-ink-2">{payload.entry}</span>
      <span className="shrink-0 text-2xs uppercase tracking-wider text-ink-3">depth {payload.depth ?? 3}</span>
    </section>
  )
}
