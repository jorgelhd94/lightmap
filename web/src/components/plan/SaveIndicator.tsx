import { Check, CircleAlert, Loader2 } from 'lucide-react'

import type { SaveState } from '@/editor/useDocumentSave'

const LABELS: Record<Exclude<SaveState, 'idle'>, { icon: typeof Check; text: string; tone: string }> =
  {
    dirty: { icon: Loader2, text: 'Unsaved', tone: 'text-ink-3' },
    saving: { icon: Loader2, text: 'Saving…', tone: 'text-ink-3' },
    stale: { icon: CircleAlert, text: 'Reload — the plan moved', tone: 'text-danger' },
  }

export function SaveIndicator({ state }: { state: SaveState }) {
  if (state === 'idle') return null
  const { icon: Icon, text, tone } = LABELS[state]

  return (
    <p className={`flex items-center gap-1.5 text-2xs ${tone}`}>
      <Icon className={`size-3 ${state === 'saving' ? 'animate-spin' : ''}`} aria-hidden />
      {text}
    </p>
  )
}
