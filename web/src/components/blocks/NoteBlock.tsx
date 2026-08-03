import type { NotePayload } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'

export function NoteBlock({ payload }: { payload: NotePayload }) {
  return <Markdown className="text-sm text-ink-2">{payload.text}</Markdown>
}
