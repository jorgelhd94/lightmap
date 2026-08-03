import { createContext, use, type ReactNode } from 'react'

export interface CommentActions {
  pending: boolean
  resolve: (commentId: string, reply: string) => void
  edit: (commentId: string, body: string) => void
  remove: (commentId: string) => void
}

const CommentActionsContext = createContext<CommentActions | null>(null)

/** Comments are rendered six levels down in three different places, so the callbacks travel by context. */
export function CommentActionsProvider({
  actions,
  children,
}: {
  actions: CommentActions
  children: ReactNode
}) {
  return <CommentActionsContext value={actions}>{children}</CommentActionsContext>
}

export function useCommentActions(): CommentActions {
  const actions = use(CommentActionsContext)
  if (!actions) throw new Error('useCommentActions must be used inside a CommentActionsProvider')
  return actions
}
