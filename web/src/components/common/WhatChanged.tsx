import { History } from 'lucide-react'

import type { TraceChange } from '@/api/types'

const VERB: Record<TraceChange['kind'], string> = {
  added: 'appeared',
  removed: 'is gone',
  retyped: 'does something else',
  relabelled: 'was renamed',
  moved: 'moved',
  linked: 'was joined',
  unlinked: 'was cut',
  unwired: 'has no producer any more',
  wired: 'got its producer back',
}

/**
 * What the last re-recording moved. Only the structural rows: a re-trace of a busy file shifts
 * every citation in it, and a list where that outnumbers the step that disappeared is one nobody
 * finishes. The rest is counted, not listed.
 */
export function WhatChanged({ changes }: { changes: TraceChange[] }) {
  const notable = changes.filter((c) => c.structural)
  if (changes.length === 0) return null

  const shifted = changes.length - notable.length

  return (
    <div className="flex shrink-0 flex-wrap items-baseline gap-x-4 gap-y-1 border-b border-line bg-flow-soft px-6 py-2 text-2xs">
      <span className="inline-flex items-center gap-1.5 font-medium text-flow">
        <History className="size-3.5" aria-hidden />
        Since the last recording
      </span>
      {notable.map((change, i) => (
        <span key={i} className="text-ink-2">
          <span className="font-medium text-ink">{change.label}</span> {VERB[change.kind]}
        </span>
      ))}
      {shifted > 0 && (
        <span className="text-ink-3">
          {shifted} citation{shifted === 1 ? '' : 's'} only moved
        </span>
      )}
    </div>
  )
}
