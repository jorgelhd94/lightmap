import type { HeadingPayload } from '@/api/types'
import { EditableProse } from '@/components/plan/edit/EditableProse'
import { usePlanEditing } from '@/components/plan/edit/PlanEditingProvider'
import { cn } from '@/lib/utils'

const LEVELS: Record<number, string> = {
  2: 'mt-10 mb-1 text-[1.1875rem] font-semibold tracking-[-0.01em] text-ink',
  3: 'mt-6 mb-0.5 text-base font-semibold text-ink',
}

export function HeadingBlock({ payload, blockId }: { payload: HeadingPayload; blockId: string }) {
  const editing = usePlanEditing()
  const className = cn(LEVELS[payload.level] ?? LEVELS[2])

  return (
    <EditableProse
      value={payload.text}
      editable={editing.enabled}
      singleLine
      placeholder="Section title"
      inputClassName={className}
      onSave={(text) => editing.patchBlock(blockId, { ...payload, text })}
    >
      {payload.level === 3 ? (
        <h4 className={className}>{payload.text}</h4>
      ) : (
        <h3 className={className}>{payload.text}</h3>
      )}
    </EditableProse>
  )
}
