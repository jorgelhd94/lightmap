import { Check, CircleCheck } from 'lucide-react'
import { useState } from 'react'

import type { PlanComment } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { relativeTime } from '@/lib/time'
import { cn } from '@/lib/utils'

interface CommentItemProps {
  comment: PlanComment
  pending: boolean
  onResolve: (commentId: string, reply: string) => void
}

export function CommentItem({ comment, pending, onResolve }: CommentItemProps) {
  const [replying, setReplying] = useState(false)
  const [reply, setReply] = useState('')

  return (
    <article
      className={cn(
        'rounded-lg border px-3 py-2.5 transition-colors',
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
        {comment.resolved && (
          <span className="ml-auto inline-flex items-center gap-1 text-2xs font-medium text-success">
            <CircleCheck className="size-3" aria-hidden />
            Resolved
          </span>
        )}
      </header>

      <Markdown className="mt-1.5 text-sm text-ink-2">{comment.body}</Markdown>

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
              onClick={() => onResolve(comment.id, reply.trim())}
            >
              {pending ? 'Resolving…' : 'Resolve'}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              className="h-7"
              onClick={() => setReplying(false)}
            >
              Cancel
            </Button>
          </div>
        </div>
      ) : (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setReplying(true)}
          className="mt-1.5 h-6 px-1.5 text-2xs text-ink-3 hover:text-ink"
        >
          Resolve with a reply
        </Button>
      )}
    </article>
  )
}
