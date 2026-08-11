import type { LucideIcon } from 'lucide-react'

import { cn } from '@/lib/utils'

interface SignalPillProps {
  icon: LucideIcon
  count: number
  label: string
  className?: string
}

/** A count that means "a human still owes this plan something". */
export function SignalPill({ icon: Icon, count, label, className }: SignalPillProps) {
  if (count <= 0) return null

  return (
    <span
      title={`${count} ${label}${count === 1 ? '' : 's'}`}
      className={cn(
        'inline-flex shrink-0 items-center gap-1 rounded-md border px-1.5 py-0.5 text-2xs font-medium',
        className,
      )}
    >
      <Icon className="size-3" aria-hidden />
      <span className="tabular">{count}</span>
      <span className="sr-only">{label}</span>
    </span>
  )
}
