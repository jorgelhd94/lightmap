import { MessageSquare, Plus } from 'lucide-react'

import type { PlanComment } from '@/api/types'
import { CommentList } from '@/components/comments/CommentList'
import { Button } from '@/components/ui/button'

interface CommentThreadProps {
  title: string
  addLabel: string
  comments: PlanComment[]
  canComment: boolean
  pending: boolean
  onComment: () => void
  onResolve: (commentId: string, reply: string) => void
}

export function CommentThread({
  title,
  addLabel,
  comments,
  canComment,
  pending,
  onComment,
  onResolve,
}: CommentThreadProps) {
  if (comments.length === 0) {
    if (!canComment) return null

    return (
      <Button
        variant="ghost"
        size="sm"
        onClick={onComment}
        className="h-7 px-2 text-2xs text-ink-3 hover:text-ink"
      >
        <MessageSquare className="size-3.5" />
        {addLabel}
      </Button>
    )
  }

  return (
    <div className="space-y-2 rounded-lg border border-line bg-sunken/60 p-2.5">
      <div className="flex items-center justify-between">
        <h3 className="text-2xs font-medium uppercase tracking-wider text-ink-3">{title}</h3>
        {canComment && (
          <Button
            variant="ghost"
            size="sm"
            onClick={onComment}
            className="h-6 gap-1 rounded-md border border-line px-2 text-2xs text-ink-3 hover:border-line-strong hover:bg-raised hover:text-ink"
          >
            <Plus className="size-3" aria-hidden />
            Add
          </Button>
        )}
      </div>

      <CommentList comments={comments} pending={pending} onResolve={onResolve} />
    </div>
  )
}
