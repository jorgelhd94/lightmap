import { Check, CircleCheck, History, MoreHorizontal, Pencil, Trash2 } from 'lucide-react'
import { useState } from 'react'

import type { PlanComment } from '@/api/types'
import { CommentComposer } from '@/components/plan/comments/CommentComposer'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { absoluteTime, relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

interface CommentCardProps {
  comment: PlanComment
  /** What the comment points at, named the way the document names it. */
  where: string
  active: boolean
  pending: boolean
  onFocus: () => void
  onEdit: (body: string) => void
  onResolve: (reply: string) => void
  onDelete: () => void
}

export function CommentCard({
  comment,
  where,
  active,
  pending,
  onFocus,
  onEdit,
  onResolve,
  onDelete,
}: CommentCardProps) {
  const [editing, setEditing] = useState(false)
  const [replying, setReplying] = useState(false)
  const [expanded, setExpanded] = useState(false)

  // Resolved is the closed state: one struck line until it is asked to open.
  if (comment.resolved && !expanded) {
    return (
      <button
        type="button"
        onClick={() => setExpanded(true)}
        className="flex w-full items-center gap-2 rounded-lg border border-line bg-sunken px-3 py-2 text-left text-xs text-ink-3 transition-colors hover:border-line-strong"
      >
        <CircleCheck className="size-3.5 shrink-0 text-success" aria-hidden />
        <span className="min-w-0 flex-1 truncate line-through">{comment.body}</span>
      </button>
    )
  }

  return (
    <article
      onClick={onFocus}
      className={cn(
        'rounded-lg border bg-surface p-3 transition-colors',
        active ? 'border-question/50' : comment.outdated ? 'border-flow/40' : 'border-line',
        comment.resolved && 'bg-sunken',
      )}
    >
      <header className="flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <div className="flex min-w-0 items-center gap-1.5">
            <p className="truncate text-xs font-medium text-ink">{comment.authorName}</p>
            {comment.outdated && <OutdatedBadge />}
          </div>
          <p className="text-2xs text-ink-3" title={absoluteTime(comment.createdAt)}>
            {relativeTime(comment.createdAt)}
            {comment.editedAt && ' · edited'}
          </p>
        </div>

        {comment.canEdit && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                disabled={pending}
                aria-label="Comment actions"
                className="size-6 shrink-0 text-ink-3 hover:text-ink"
              >
                <MoreHorizontal className="size-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onSelect={() => setEditing(true)}>
                <Pencil className="size-4" />
                Edit
              </DropdownMenuItem>
              <DropdownMenuItem onSelect={() => setReplying(true)}>
                <Check className="size-4" />
                Resolve
              </DropdownMenuItem>
              <DropdownMenuItem variant="destructive" onSelect={onDelete}>
                <Trash2 className="size-4" />
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </header>

      <p className="mt-1 truncate text-2xs text-ink-3">{where}</p>

      {editing ? (
        <CommentComposer
          className="mt-2"
          initial={comment.body}
          submitLabel="Save"
          pending={pending}
          onSubmit={(body) => {
            setEditing(false)
            onEdit(body)
          }}
          onCancel={() => setEditing(false)}
        />
      ) : (
        <p className="mt-2 whitespace-pre-wrap text-doc text-ink-2">{comment.body}</p>
      )}

      {comment.reply && (
        <div className="mt-3 border-l-2 border-success/40 pl-3">
          <p className="text-2xs font-medium uppercase tracking-wide text-success">Answered</p>
          <p className="mt-1 whitespace-pre-wrap text-doc text-ink-2">{comment.reply}</p>
        </div>
      )}

      {/* An answer is what an agent owes over MCP; a reviewer closing their own remark may say
          nothing, so the box is offered and the button does not wait for it. */}
      {!comment.resolved &&
        (replying ? (
          <CommentComposer
            className="mt-3"
            placeholder="What changed, or why it stays as it is — optional"
            submitLabel="Resolve"
            allowEmpty
            pending={pending}
            onSubmit={onResolve}
            onCancel={() => setReplying(false)}
          />
        ) : (
          <button
            type="button"
            onClick={() => setReplying(true)}
            className="mt-3 text-2xs text-ink-3 transition-colors hover:text-ink-2"
          >
            Resolve…
          </button>
        ))}

      {comment.resolved && expanded && (
        <button
          type="button"
          onClick={() => setExpanded(false)}
          className="mt-3 text-2xs text-ink-3 transition-colors hover:text-ink-2"
        >
          Collapse
        </button>
      )}
    </article>
  )
}

/** Says the block moved under the remark. It does not say the agent got it right — that is the read. */
function OutdatedBadge() {
  return (
    <span
      title="The block this points at changed after the comment was written"
      className="inline-flex shrink-0 items-center gap-1 rounded border border-flow/30 bg-flow-soft px-1 py-px text-2xs font-medium text-flow"
    >
      <History className="size-3" aria-hidden />
      Outdated
    </span>
  )
}
