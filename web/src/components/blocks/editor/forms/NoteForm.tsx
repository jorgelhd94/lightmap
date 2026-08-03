import type { NotePayload } from '@/api/types'
import { FieldRow } from '@/components/blocks/editor/forms/FieldRow'
import type { BlockFormProps } from '@/components/blocks/editor/forms/types'
import { Textarea } from '@/components/ui/textarea'

export function NoteForm({ value, onChange }: BlockFormProps<NotePayload>) {
  return (
    <FieldRow label="Text" htmlFor="note-text" hint="Markdown is rendered.">
      <Textarea
        id="note-text"
        rows={6}
        value={value.text}
        onChange={(event) => onChange({ ...value, text: event.target.value })}
        className="resize-y bg-sunken text-sm"
      />
    </FieldRow>
  )
}
