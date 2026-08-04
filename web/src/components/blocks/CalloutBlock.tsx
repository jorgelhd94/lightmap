import type { CalloutPayload } from '@/api/types'
import { CALLOUT_TONES } from '@/components/blocks/calloutTone'
import { Markdown } from '@/components/common/Markdown'
import { EditableProse } from '@/components/plan/edit/EditableProse'
import { usePlanEditing } from '@/components/plan/edit/PlanEditingProvider'
import { cn } from '@/lib/utils'

export function CalloutBlock({ payload, blockId }: { payload: CalloutPayload; blockId: string }) {
  const tone = CALLOUT_TONES[payload.tone] ?? CALLOUT_TONES.info
  const editing = usePlanEditing()
  const patch = (next: Partial<CalloutPayload>) =>
    editing.patchBlock(blockId, { ...payload, ...next })

  return (
    <div className={cn('flex gap-3 rounded-md px-4 py-3', tone.fill)}>
      <tone.icon className={cn('mt-0.5 size-4 shrink-0', tone.accent)} aria-hidden />
      <div className="min-w-0 flex-1">
        {(payload.title || editing.enabled) && (
          <EditableProse
            value={payload.title ?? ''}
            editable={editing.enabled}
            singleLine
            placeholder="Add a title"
            className="mb-1"
            inputClassName={cn('text-sm font-semibold', tone.accent)}
            onSave={(title) => patch({ title })}
          >
            <p className={cn('text-sm font-semibold', tone.accent)}>{payload.title}</p>
          </EditableProse>
        )}
        <EditableProse
          value={payload.text}
          editable={editing.enabled}
          placeholder="What must not be missed?"
          inputClassName="text-sm leading-relaxed text-ink-2"
          onSave={(text) => patch({ text })}
        >
          <Markdown className="text-sm text-ink-2">{payload.text}</Markdown>
        </EditableProse>
      </div>
    </div>
  )
}
