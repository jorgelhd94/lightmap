import { ClampedProse } from '@/components/common/ClampedProse'
import type { CalloutPayload } from '@/api/types'
import { CALLOUT_TONES } from '@/components/blocks/calloutTone'
import { cn } from '@/lib/utils'

export function CalloutBlock({ payload }: { payload: CalloutPayload }) {
  const tone = CALLOUT_TONES[payload.tone] ?? CALLOUT_TONES.info

  return (
    <div className={cn('flex gap-3 rounded-xl border px-3.5 py-3', tone.rail)}>
      <tone.icon className={cn('mt-0.5 size-4 shrink-0', tone.accent)} aria-hidden />
      <div className="min-w-0 flex-1">
        {payload.title && (
          <p className={cn('mb-1 text-sm font-semibold', tone.accent)}>{payload.title}</p>
        )}
        <ClampedProse lines={5} className="text-sm text-ink-2">{payload.text}</ClampedProse>
      </div>
    </div>
  )
}
