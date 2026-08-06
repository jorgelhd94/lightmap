import { toast } from 'sonner'

import {
  useAddComment,
  useDeleteComment,
  useEditComment,
  useResolveComment,
} from '@/api/queries'

export interface CommentActions {
  add: (blockId: string, body: string, onDone?: () => void) => void
  edit: (commentId: string, body: string) => void
  resolve: (commentId: string, reply: string) => void
  remove: (commentId: string) => void
  pending: boolean
}

/** One set of mutations for both places a thread is read: the panel and the block's own popover. */
export function useCommentActions(planId: string): CommentActions {
  const add = useAddComment(planId)
  const edit = useEditComment(planId)
  const resolve = useResolveComment(planId)
  const remove = useDeleteComment(planId)

  const onError = (error: unknown) =>
    toast.error(error instanceof Error ? error.message : String(error))

  return {
    add: (blockId, body, onDone) =>
      add.mutate({ blockId, body }, { onSuccess: () => onDone?.(), onError }),
    edit: (commentId, body) => edit.mutate({ commentId, body }, { onError }),
    resolve: (commentId, reply) => resolve.mutate({ commentId, reply }, { onError }),
    remove: (commentId) => remove.mutate(commentId, { onError }),
    pending: add.isPending || edit.isPending || resolve.isPending || remove.isPending,
  }
}
