import type { PlanStatus } from '@/api/types'
import { STATUS_META } from '@/lib/status'
import { cn } from '@/lib/utils'

interface StatusBadgeProps {
  status: PlanStatus
  /** Drops the icon and tightens the padding, for dense rows. */
  compact?: boolean
  className?: string
}

export function StatusBadge({ status, compact = false, className }: StatusBadgeProps) {
  const meta = STATUS_META[status]

  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center gap-1.5 rounded-md border font-medium',
        compact ? 'px-1.5 py-0.5 text-2xs' : 'px-2 py-0.5 text-xs',
        meta.chip,
        className,
      )}
    >
      {compact ? (
        <span className={cn('size-1.5 rounded-full', meta.dot)} aria-hidden />
      ) : (
        <meta.icon className="size-3.5" aria-hidden />
      )}
      {meta.label}
    </span>
  )
}
