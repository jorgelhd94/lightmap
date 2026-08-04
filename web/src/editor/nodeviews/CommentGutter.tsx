import { MessageSquare } from 'lucide-react'

import { cn } from '@/lib/utils'

interface CommentGutterProps {
  count: number
  canComment: boolean
  onComment: () => void
}

/** Notion keeps its controls out of the text measure; comments get the right gutter, not a header bar. */
export function CommentGutter({ count, canComment, onComment }: CommentGutterProps) {
  if (!canComment && count === 0) return null

  return (
    <button
      type="button"
      onClick={onComment}
      disabled={!canComment}
      className={cn(
        'absolute -right-9 top-1 flex items-center gap-1 rounded px-1.5 py-1 text-2xs font-medium transition',
        'focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        count > 0
          ? 'text-brand-hi'
          : 'text-ink-3 opacity-0 hover:text-ink group-hover/node:opacity-100',
      )}
    >
      <MessageSquare className="size-3.5" />
      {count > 0 && <span className="tabular">{count}</span>}
      <span className="sr-only">{count > 0 ? `${count} comments` : 'Comment'}</span>
    </button>
  )
}
