import type { PlanComment } from '@/api/types'
import { CommentCard } from '@/components/plan/comments/CommentCard'
import { CommentComposer } from '@/components/plan/comments/CommentComposer'
import type { CommentActions } from '@/components/plan/comments/useCommentActions'

interface BlockThreadProps {
  blockId: string
  /** Already narrowed to this block, open ones first. */
  comments: PlanComment[]
  where: string
  actions: CommentActions
  onDone: () => void
}

/**
 * What one block has to say, beside the block itself. The panel is for reading the plan's whole
 * conversation; this is for having it where the thing being discussed is still on screen.
 */
export function BlockThread({ blockId, comments, where, actions, onDone }: BlockThreadProps) {
  return (
    <div className="flex max-h-[26rem] w-80 flex-col gap-2 overflow-y-auto">
      <p className="truncate text-2xs text-ink-3">On {where}</p>

      {comments.map((comment) => (
        <CommentCard
          key={comment.id}
          comment={comment}
          where={where}
          active={false}
          pending={actions.pending}
          onFocus={() => {}}
          onEdit={(body) => actions.edit(comment.id, body)}
          onResolve={(reply) => actions.resolve(comment.id, reply)}
          onDelete={() => actions.remove(comment.id)}
        />
      ))}

      <CommentComposer
        placeholder={comments.length > 0 ? 'Add another…' : 'Leave a comment…'}
        submitLabel="Comment"
        pending={actions.pending}
        onCancel={onDone}
        onSubmit={(body) => actions.add(blockId, body, onDone)}
      />
    </div>
  )
}
