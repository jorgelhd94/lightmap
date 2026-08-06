import { ChevronDown, History } from 'lucide-react'
import { useState } from 'react'

import type { PlanChange } from '@/api/types'
import { CHANGE_META, CHANGE_ORDER } from '@/lib/change'
import { relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

interface WhatChangedProps {
  changes: PlanChange[]
  /** Names a block the way the document does; a removed one is no longer there to name. */
  describe: (blockId: string) => string
  onJump: (blockId: string) => void
}

/**
 * What the agent did since the reviewer last decided. Derived from `plan.Diff` on the server, so
 * it cannot drift from what actually happened — the agent never writes this list.
 */
export function WhatChanged({ changes, describe, onJump }: WhatChangedProps) {
  const [open, setOpen] = useState(true)
  if (changes.length === 0) return null

  const sorted = [...changes].sort(
    (a, b) => CHANGE_ORDER.indexOf(a.kind) - CHANGE_ORDER.indexOf(b.kind),
  )
  const latest = changes.reduce((a, b) => (a.createdAt > b.createdAt ? a : b))

  return (
    <section className="mb-8 overflow-hidden rounded-lg border border-question/30 bg-question-soft/30">
      <button
        type="button"
        onClick={() => setOpen((was) => !was)}
        aria-expanded={open}
        className="flex w-full items-center gap-2 px-4 py-2.5 text-left"
      >
        <History className="size-4 shrink-0 text-question" aria-hidden />
        <span className="flex-1 text-xs font-medium text-ink">
          What changed since your last review
        </span>
        <span className="text-2xs text-ink-3">{relativeTime(latest.createdAt)}</span>
        <ChevronDown
          className={cn('size-4 shrink-0 text-ink-3 transition-transform', open && 'rotate-180')}
          aria-hidden
        />
      </button>

      {open && (
        <ul className="border-t border-question/20 px-2 py-1.5">
          {sorted.map((change) => (
            <li key={change.id}>
              <Row change={change} describe={describe} onJump={onJump} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function Row({
  change,
  describe,
  onJump,
}: {
  change: PlanChange
  describe: (blockId: string) => string
  onJump: (blockId: string) => void
}) {
  const meta = CHANGE_META[change.kind]
  // A removed block is not in the document any more, so only its type is left to name it by.
  const gone = change.kind === 'block_removed'
  const what =
    change.kind === 'plan_edited'
      ? `the plan ${change.field}`
      : gone
        ? `a ${change.blockType ?? 'block'}`
        : describe(change.blockId ?? '')

  const body = (
    <>
      <meta.icon className={cn('size-3.5 shrink-0', meta.text)} aria-hidden />
      <span className={cn('shrink-0 font-medium', meta.text)}>{meta.label}</span>
      <span className="min-w-0 flex-1 truncate text-ink-2">{what}</span>
    </>
  )

  if (gone || !change.blockId) {
    return <span className="flex items-center gap-2 px-2 py-1 text-xs">{body}</span>
  }

  return (
    <button
      type="button"
      onClick={() => onJump(change.blockId as string)}
      className="flex w-full items-center gap-2 rounded px-2 py-1 text-left text-xs transition-colors hover:bg-question-soft"
    >
      {body}
    </button>
  )
}

/** The blocks a marker belongs on — everything the diff names that is still in the document. */
export function changedBlockIds(changes: PlanChange[]): Set<string> {
  const ids = new Set<string>()
  for (const change of changes) {
    if (change.blockId && change.kind !== 'block_removed') ids.add(change.blockId)
  }
  return ids
}
