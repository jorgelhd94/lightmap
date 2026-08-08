import { MessageSquarePlus, X } from 'lucide-react'
import { useState } from 'react'

import type { Plan, PlanComment } from '@/api/types'
import { CommentCard } from '@/components/plan/comments/CommentCard'
import type { CommentActions } from '@/components/plan/comments/useCommentActions'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

type Tab = 'open' | 'resolved'

interface CommentsPanelProps {
  plan: Plan
  /** The block whose own thread is open beside it, so the panel can mark the same one. */
  active: string | null
  /** Names a block the way the document does, so a card says what it points at. */
  describe: (blockId: string) => string
  actions: CommentActions
  onClose: () => void
  onFocusBlock: (blockId: string) => void
}

/**
 * The plan's whole conversation. Writing happens beside the block being discussed, not here — a
 * comment is about something, and the something has to be on screen. Threads are one comment and
 * one answer, because the domain refuses to resolve without one.
 */
export function CommentsPanel({
  plan,
  active,
  describe,
  actions,
  onClose,
  onFocusBlock,
}: CommentsPanelProps) {
  const [tab, setTab] = useState<Tab>('open')

  const sorted = [...plan.comments].sort((a, b) => a.createdAt.localeCompare(b.createdAt))
  const open = sorted.filter((c) => !c.resolved)
  const resolved = sorted.filter((c) => c.resolved)
  const showing = tab === 'open' ? open : resolved

  return (
    <aside className="flex h-full w-80 shrink-0 flex-col border-l border-line bg-surface">
      <header className="flex h-14 shrink-0 items-center gap-2 border-b border-line px-4">
        <h2 className="flex-1 text-sm font-semibold text-ink">Comments</h2>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Close comments"
          onClick={onClose}
          className="size-7 text-ink-3 hover:text-ink"
        >
          <X className="size-4" />
        </Button>
      </header>

      <div className="flex shrink-0 gap-1 border-b border-line px-3 pt-2">
        <Tabs count={open.length} label="Open" active={tab === 'open'} onClick={() => setTab('open')} />
        <Tabs
          count={resolved.length}
          label="Resolved"
          active={tab === 'resolved'}
          onClick={() => setTab('resolved')}
        />
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto p-3">
        {showing.length === 0 && <Empty tab={tab} />}

        {showing.map((comment) => (
          <CommentCard
            key={comment.id}
            comment={comment}
            where={describe(comment.blockId)}
            active={comment.blockId !== '' && comment.blockId === active}
            pending={actions.pending}
            onFocus={() => comment.blockId && onFocusBlock(comment.blockId)}
            onEdit={(body) => actions.edit(comment.id, body)}
            onResolve={(reply) => actions.resolve(comment.id, reply)}
            onDelete={() => actions.remove(comment.id)}
          />
        ))}
      </div>
    </aside>
  )
}

function Tabs({
  count,
  label,
  active,
  onClick,
}: {
  count: number
  label: string
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        '-mb-px flex items-center gap-1.5 border-b-2 px-2.5 pb-2 text-xs transition-colors',
        active ? 'border-brand text-ink' : 'border-transparent text-ink-3 hover:text-ink-2',
      )}
    >
      {label}
      <span
        className={cn(
          'rounded px-1 text-2xs',
          active ? 'bg-brand-soft text-brand-hi' : 'bg-raised text-ink-3',
        )}
      >
        {count}
      </span>
    </button>
  )
}

function Empty({ tab }: { tab: Tab }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
      <MessageSquarePlus className="size-6 text-ink-3" aria-hidden />
      <p className="text-xs text-ink-3">
        {tab === 'open'
          ? 'Nothing open. Hover a block and use the tab in its margin to leave the first comment — it is what the agent reads back.'
          : 'Nothing resolved yet.'}
      </p>
    </div>
  )
}

/** Open comments per block, which is what marks a block in the margin. */
export function openCountsByBlock(comments: PlanComment[]): Record<string, number> {
  const counts: Record<string, number> = {}
  for (const comment of comments) {
    if (comment.resolved || !comment.blockId) continue
    counts[comment.blockId] = (counts[comment.blockId] ?? 0) + 1
  }
  return counts
}

/** Blocks whose open feedback went stale, so the margin says it without the thread being opened. */
export function outdatedBlocks(comments: PlanComment[]): Set<string> {
  const out = new Set<string>()
  for (const comment of comments) {
    if (comment.outdated && comment.blockId) out.add(comment.blockId)
  }
  return out
}
