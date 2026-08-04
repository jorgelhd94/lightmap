import type { NotePayload } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'
import { EditableProse } from '@/components/plan/edit/EditableProse'
import { usePlanEditing } from '@/components/plan/edit/PlanEditingProvider'

export function NoteBlock({ payload, blockId }: { payload: NotePayload; blockId: string }) {
  const editing = usePlanEditing()

  return (
    <EditableProse
      value={payload.text}
      editable={editing.enabled}
      placeholder="Write a note"
      inputClassName="text-sm leading-relaxed text-ink-2"
      onSave={(text) => editing.patchBlock(blockId, { ...payload, text })}
    >
      <Markdown className="text-sm text-ink-2">{payload.text}</Markdown>
    </EditableProse>
  )
}
