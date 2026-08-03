import { Pencil, Trash2 } from 'lucide-react'

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

const CONTROL =
  'rounded p-1 text-ink-3 opacity-0 transition hover:bg-surface hover:text-ink focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring group-hover/comment:opacity-100'

interface CommentActionsProps {
  pending: boolean
  onEdit: () => void
  onDelete: () => void
}

export function CommentActions({ pending, onEdit, onDelete }: CommentActionsProps) {
  return (
    <div className="ml-auto flex shrink-0 items-center gap-0.5">
      <Tooltip>
        <TooltipTrigger asChild>
          <button type="button" onClick={onEdit} disabled={pending} className={CONTROL}>
            <Pencil className="size-3.5" />
            <span className="sr-only">Edit this comment</span>
          </button>
        </TooltipTrigger>
        <TooltipContent>Edit</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger asChild>
          <button
            type="button"
            onClick={onDelete}
            disabled={pending}
            className={cn(CONTROL, 'hover:text-danger')}
          >
            <Trash2 className="size-3.5" />
            <span className="sr-only">Delete this comment</span>
          </button>
        </TooltipTrigger>
        <TooltipContent>Delete</TooltipContent>
      </Tooltip>
    </div>
  )
}
