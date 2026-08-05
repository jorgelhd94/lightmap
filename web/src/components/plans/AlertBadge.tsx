import type { CalloutTone } from '@/api/types'
import { TONE_META } from '@/lib/callout'
import { cn } from '@/lib/utils'

interface AlertBadgeProps {
  tone: CalloutTone
  compact?: boolean
  className?: string
}

/**
 * The loudest callout in a plan, on the row that lists it — so the queue says which one bites
 * before anyone opens it. Only warning and danger ever reach here; the server decides that.
 */
export function AlertBadge({ tone, compact = false, className }: AlertBadgeProps) {
  const meta = TONE_META[tone]
  if (!meta) return null

  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center gap-1.5 rounded-md border border-line font-medium',
        compact ? 'px-1.5 py-0.5 text-2xs' : 'px-2 py-0.5 text-xs',
        meta.panel,
        meta.text,
        className,
      )}
    >
      <meta.icon className={compact ? 'size-3' : 'size-3.5'} aria-hidden />
      {meta.label}
    </span>
  )
}
