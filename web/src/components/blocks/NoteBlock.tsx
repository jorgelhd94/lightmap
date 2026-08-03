import { ClampedProse } from '@/components/common/ClampedProse'
import type { NotePayload } from '@/api/types'

export function NoteBlock({ payload }: { payload: NotePayload }) {
  return <ClampedProse lines={6} className="text-sm text-ink-2">{payload.text}</ClampedProse>
}
