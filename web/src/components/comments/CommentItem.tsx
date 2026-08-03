import { Check, CircleCheck } from 'lucide-react'
import { useState } from 'react'

import type { PlanComment } from '@/api/types'
import { CommentActions } from '@/components/comments/CommentActions'
import { useCommentActions } from '@/components/comments/CommentActionsProvider'
import { CommentBodyEditor } from '@/components/comments/CommentBodyEditor'
import { DeleteCommentDialog } from '@/components/comments/DeleteCommentDialog'
import { Markdown } from '@/components/common/Markdown'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

export function CommentItem({ comment }: { comment: PlanComment }) {
  const { pending, resolve, edit, remove } = useCommentActions()
  const [replying, setReplying] = useState(false)
  const [reply, setReply] = useState('')
  const [editing, setEditing] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  return (
    <article
      className={cn(
        'group/comment rounded-lg border px-3 py-2.5 transition-colors',
        comment.resolved ? 'border-line bg-sunken' : 'border-line-strong bg-raised',
      )}
    >
      <header className="flex items-center gap-2">
        <Avatar className="size-5">
          <AvatarFallback className="bg-surface text-[0.625rem] font-medium text-ink-2">
            {comment.authorName.slice(0, 2).toUpperCase()}
          </AvatarFallback>
        </Avatar>
        <span className="text-xs font-medium text-ink">{comment.authorName}</span>
        <span className="text-2xs text-ink-3">{relativeTime(comment.createdAt)}</span>
        {comment.editedAt && (
          <span className="text-2xs text-ink-3" title={`Edited ${relativeTime(comment.editedAt)}`}>
            · edited
          </span>
        )}

        {comment.resolved && (
          <span className="ml-auto inline-flex items-center gap-1 text-2xs font-medium text-success">
            <CircleCheck className="size-3" aria-hidden />
            Resolved
          </span>
        )}
        {comment.canEdit && !editing && (
          <CommentActions
            pending={pending}
            onEdit={() => setEditing(true)}
            onDelete={() => setConfirmingDelete(true)}
          />
        )}
      </header>

      {editing ? (
        <CommentBodyEditor
          body={comment.body}
          pending={pending}
          onSave={(body) => {
            edit(comment.id, body)
            setEditing(false)
          }}
          onCancel={() => setEditing(false)}
        />
      ) : (
        <Markdown className="mt-1.5 text-sm text-ink-2">{comment.body}</Markdown>
      )}

      {comment.resolved ? (
        <div className="mt-2 flex gap-2 rounded-md border border-success/25 bg-success-soft px-2.5 py-1.5 text-xs text-ink-2">
          <Check className="mt-0.5 size-3.5 shrink-0 text-success" aria-hidden />
          <Markdown className="min-w-0 text-xs text-ink-2">{comment.reply}</Markdown>
        </div>
      ) : replying ? (
        <div className="mt-2 space-y-2">
          <Textarea
            value={reply}
            onChange={(event) => setReply(event.target.value)}
            rows={2}
            autoFocus
            placeholder="How was this addressed?"
            className="resize-y bg-sunken text-sm"
          />
          <div className="flex gap-2">
            <Button
              size="sm"
              className="h-7"
              disabled={pending || !reply.trim()}
              onClick={() => resolve(comment.id, reply.trim())}
            >
              {pending ? 'Resolving…' : 'Resolve'}
            </Button>
            <Button variant="ghost" size="sm" className="h-7" onClick={() => setReplying(false)}>
              Cancel
            </Button>
          </div>
        </div>
      ) : (
        !editing && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setReplying(true)}
            className="mt-1.5 h-6 px-1.5 text-2xs text-ink-3 hover:text-ink"
          >
            Resolve with a reply
          </Button>
        )
      )}

      <DeleteCommentDialog
        body={comment.body}
        open={confirmingDelete}
        pending={pending}
        onConfirm={() => {
          remove(comment.id)
          setConfirmingDelete(false)
        }}
        onOpenChange={setConfirmingDelete}
      />
    </article>
  )
}
