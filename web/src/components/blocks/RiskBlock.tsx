import { ClampedProse } from '@/components/common/ClampedProse'
import type { RiskPayload } from '@/api/types'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

export function RiskBlock({ payload }: { payload: RiskPayload }) {
  const meta = RISK_META[payload.level]

  return (
    <div className="flex gap-3">
      <meta.icon className={cn('mt-0.5 size-4 shrink-0', meta.text)} aria-hidden />
      <div className="min-w-0 flex-1 space-y-1">
        <p className={cn('text-2xs font-medium uppercase tracking-wider', meta.text)}>
          {meta.label}
        </p>
        <ClampedProse lines={5} className="text-sm text-ink-2">{payload.text}</ClampedProse>
      </div>
    </div>
  )
}
