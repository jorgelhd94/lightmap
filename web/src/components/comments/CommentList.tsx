import type { PlanComment } from '@/api/types'
import { CommentItem } from '@/components/comments/CommentItem'

interface CommentListProps {
  comments: PlanComment[]
  emptyLabel?: string
}

export function CommentList({ comments, emptyLabel }: CommentListProps) {
  if (comments.length === 0) {
    return emptyLabel ? <p className="text-[11px] text-ink-3">{emptyLabel}</p> : null
  }

  const unresolved = comments.filter((comment) => !comment.resolved)
  const resolved = comments.filter((comment) => comment.resolved)

  return (
    <div className="space-y-2">
      {[...unresolved, ...resolved].map((comment) => (
        <CommentItem key={comment.id} comment={comment} />
      ))}
    </div>
  )
}
