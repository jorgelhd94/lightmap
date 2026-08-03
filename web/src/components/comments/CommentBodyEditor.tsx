import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

interface CommentBodyEditorProps {
  body: string
  pending: boolean
  onSave: (body: string) => void
  onCancel: () => void
}

export function CommentBodyEditor({ body, pending, onSave, onCancel }: CommentBodyEditorProps) {
  const [draft, setDraft] = useState(body)
  const trimmed = draft.trim()
  const save = () => {
    if (trimmed) onSave(trimmed)
  }

  return (
    <div className="mt-1.5 space-y-2">
      <Textarea
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Escape') onCancel()
          if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) save()
        }}
        rows={3}
        autoFocus
        className="resize-y bg-sunken text-sm"
      />
      <div className="flex items-center gap-2">
        <Button
          size="sm"
          className="h-7"
          disabled={pending || !trimmed || trimmed === body}
          onClick={save}
        >
          {pending ? 'Saving…' : 'Save'}
        </Button>
        <Button variant="ghost" size="sm" className="h-7" onClick={onCancel}>
          Cancel
        </Button>
        <span className="text-2xs text-ink-3">⌘↵ to save · Esc to cancel</span>
      </div>
    </div>
  )
}
