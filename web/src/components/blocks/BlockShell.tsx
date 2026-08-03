import { MessageSquare, Pencil } from 'lucide-react'
import type { ReactNode } from 'react'

import type { BlockType } from '@/api/types'
import { ChangedBadge } from '@/components/plan/ChangedBadge'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { ACCENT, BLOCK_META } from '@/lib/blockMeta'
import { cn } from '@/lib/utils'

/** Block kinds that mean "look at me"; the rest stay visually quiet. */
const LOUD: BlockType[] = ['open_question', 'risk']

interface BlockShellProps {
  type: BlockType
  /** Shown next to the label: a route, a filename, a model name. */
  meta?: ReactNode
  /** Block-specific header controls, e.g. a copy button. */
  actions?: ReactNode
  commentCount?: number
  selected?: boolean
  changed?: boolean
  onComment?: () => void
  onEdit?: () => void
  children: ReactNode
}

export function BlockShell({
  type,
  meta,
  actions,
  commentCount = 0,
  selected = false,
  changed = false,
  onComment,
  onEdit,
  children,
}: BlockShellProps) {
  const block = BLOCK_META[type]
  const accent = ACCENT[block.accent]
  const loud = LOUD.includes(type)

  return (
    <section
      className={cn(
        'group/block overflow-hidden rounded-xl border bg-surface shadow-e1 transition-colors',
        loud ? accent.border : 'border-line',
        selected && cn('ring-2', accent.ring),
      )}
    >
      <header className="flex items-center gap-2 border-b border-line/70 px-3 py-2">
        <span
          className={cn(
            'grid size-5 shrink-0 place-items-center rounded-md border',
            accent.border,
            accent.bg,
            accent.text,
          )}
          aria-hidden
        >
          <block.icon className="size-3" />
        </span>

        <span className="shrink-0 text-xs font-medium text-ink-2">{block.label}</span>

        {meta && (
          <span className="min-w-0 flex-1 truncate text-xs text-ink-3">{meta}</span>
        )}
        {!meta && <span className="flex-1" aria-hidden />}

        {changed && <ChangedBadge />}

        <div className="flex shrink-0 items-center gap-0.5">
          {actions}

          {onEdit && (
            <Tooltip>
              <TooltipTrigger asChild>
                <button
                  type="button"
                  onClick={onEdit}
                  className="rounded p-1 text-ink-3 opacity-0 transition hover:bg-raised hover:text-ink focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring group-hover/block:opacity-100"
                >
                  <Pencil className="size-3.5" />
                  <span className="sr-only">Edit block</span>
                </button>
              </TooltipTrigger>
              <TooltipContent>Edit this block</TooltipContent>
            </Tooltip>
          )}

          {onComment && (
            <Tooltip>
              <TooltipTrigger asChild>
                <button
                  type="button"
                  onClick={onComment}
                  className={cn(
                    'flex items-center gap-1 rounded px-1.5 py-1 text-2xs font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                    commentCount > 0
                      ? 'bg-brand-soft text-brand-hi'
                      : 'text-ink-3 opacity-0 hover:bg-raised hover:text-ink focus-visible:opacity-100 group-hover/block:opacity-100',
                  )}
                >
                  <MessageSquare className="size-3.5" />
                  {commentCount > 0 && <span className="tabular">{commentCount}</span>}
                  <span className="sr-only">Comment on this block</span>
                </button>
              </TooltipTrigger>
              <TooltipContent>
                {commentCount > 0 ? `${commentCount} comment(s)` : 'Comment on this block'}
              </TooltipContent>
            </Tooltip>
          )}
        </div>
      </header>

      <div className="p-3">{children}</div>
    </section>
  )
}
