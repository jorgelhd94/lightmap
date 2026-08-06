import { MessageSquarePlus, X } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import {
  useAddComment,
  useDeleteComment,
  useEditComment,
  useResolveComment,
} from '@/api/queries'
import type { Plan, PlanComment } from '@/api/types'
import { CommentCard } from '@/components/plan/comments/CommentCard'
import { CommentComposer } from '@/components/plan/comments/CommentComposer'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

type Tab = 'open' | 'resolved'

interface CommentsPanelProps {
  plan: Plan
  /** The block a new comment is being written against, if the reviewer picked one. */
  target: string | null
  /** Names a block the way the document does, so a card says what it points at. */
  describe: (blockId: string) => string
  onClose: () => void
  onTargetChange: (blockId: string | null) => void
}

/**
 * The review's other half. Threads are one comment and one answer — the domain refuses to resolve
 * without one — so there is no message chain here, and resolving is what answering does.
 */
export function CommentsPanel({
  plan,
  target,
  describe,
  onClose,
  onTargetChange,
}: CommentsPanelProps) {
  const [tab, setTab] = useState<Tab>('open')

  const add = useAddComment(plan.id)
  const resolve = useResolveComment(plan.id)
  const edit = useEditComment(plan.id)
  const remove = useDeleteComment(plan.id)
  const pending = add.isPending || resolve.isPending || edit.isPending || remove.isPending

  const sorted = [...plan.comments].sort((a, b) => a.createdAt.localeCompare(b.createdAt))
  const open = sorted.filter((c) => !c.resolved)
  const resolved = sorted.filter((c) => c.resolved)
  const showing = tab === 'open' ? open : resolved

  const fail = (error: unknown) =>
    toast.error(error instanceof Error ? error.message : String(error))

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
        {target && (
          <div className="rounded-lg border border-question/40 bg-question-soft/40 p-3">
            <p className="mb-2 truncate text-2xs text-ink-3">On {describe(target)}</p>
            <CommentComposer
              submitLabel="Comment"
              pending={pending}
              onCancel={() => onTargetChange(null)}
              onSubmit={(body) =>
                add.mutate(
                  { blockId: target, body },
                  { onSuccess: () => onTargetChange(null), onError: fail },
                )
              }
            />
          </div>
        )}

        {showing.length === 0 && !target && <Empty tab={tab} />}

        {showing.map((comment) => (
          <CommentCard
            key={comment.id}
            comment={comment}
            where={describe(comment.blockId)}
            active={comment.blockId === target}
            pending={pending}
            onFocus={() => onTargetChange(null)}
            onEdit={(body) => edit.mutate({ commentId: comment.id, body }, { onError: fail })}
            onResolve={(reply) =>
              resolve.mutate({ commentId: comment.id, reply }, { onError: fail })
            }
            onDelete={() => remove.mutate(comment.id, { onError: fail })}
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
