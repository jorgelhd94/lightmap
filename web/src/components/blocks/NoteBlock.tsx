import { Markdown } from '@/components/common/Markdown'
import type { NotePayload } from '@/api/types'

export function NoteBlock({ payload }: { payload: NotePayload }) {
  return <Markdown className="text-sm text-ink-2">{payload.text}</Markdown>
}
