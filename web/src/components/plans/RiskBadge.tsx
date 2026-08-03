import type { Risk } from '@/api/types'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

interface RiskBadgeProps {
  risk: Risk
  /** Short label without the word "risk", for dense rows. */
  compact?: boolean
  className?: string
}

export function RiskBadge({ risk, compact = false, className }: RiskBadgeProps) {
  const meta = RISK_META[risk]

  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center gap-1.5 rounded-md border font-medium',
        compact ? 'px-1.5 py-0.5 text-2xs' : 'px-2 py-0.5 text-xs',
        meta.chip,
        className,
      )}
    >
      <meta.icon className={compact ? 'size-3' : 'size-3.5'} aria-hidden />
      {compact ? meta.short : meta.label}
    </span>
  )
}
