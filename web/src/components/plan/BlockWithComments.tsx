import type { PlanBlock, PlanComment } from '@/api/types'
import { BlockRenderer } from '@/components/blocks/BlockRenderer'
import { CommentList } from '@/components/comments/CommentList'

interface BlockWithCommentsProps {
  block: PlanBlock
  comments: PlanComment[]
  canComment: boolean
  canEdit: boolean
  pending: boolean
  onComment: (blockId: string) => void
  onResolveComment: (commentId: string, reply: string) => void
  onAnswer: (blockId: string, answer: string) => void
  onEdit: (block: PlanBlock) => void
}

// Feedback lives directly under the thing it is about, which is what makes the
// anchor useful to the agent later.
export function BlockWithComments({
  block,
  comments,
  canComment,
  canEdit,
  pending,
  onComment,
  onResolveComment,
  onAnswer,
  onEdit,
}: BlockWithCommentsProps) {
  return (
    <div className="space-y-2">
      <BlockRenderer
        block={block}
        commentCount={comments.length}
        canAnswer={canComment}
        pending={pending}
        onComment={canComment ? onComment : undefined}
        onAnswer={onAnswer}
        onEdit={canEdit ? onEdit : undefined}
      />

      {comments.length > 0 && (
        <div className="ml-3 space-y-2 border-l border-line pl-4">
          <CommentList comments={comments} pending={pending} onResolve={onResolveComment} />
        </div>
      )}
    </div>
  )
}
