import { MessageSquare } from 'lucide-react'
import { useEffect, useState, type FormEvent, type KeyboardEvent } from 'react'

import type { Plan } from '@/api/types'
import { describeAnchor, type CommentAnchor } from '@/components/comments/anchor'
import { ErrorState } from '@/components/common/States'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'

interface CommentDialogProps {
  plan: Plan
  anchor: CommentAnchor | null
  pending: boolean
  error: unknown
  onSubmit: (body: string) => void
  onClose: () => void
}

// One dialog for every anchor, rather than a composer inlined at each of the
// three levels: the reviewer always gets the same box, and it says out loud
// which part of the plan the comment will hang off.
export function CommentDialog({
  plan,
  anchor,
  pending,
  error,
  onSubmit,
  onClose,
}: CommentDialogProps) {
  const [body, setBody] = useState('')

  useEffect(() => setBody(''), [anchor])

  if (!anchor) return null

  const { label, detail } = describeAnchor(plan, anchor)

  const send = () => {
    const trimmed = body.trim()
    if (trimmed) onSubmit(trimmed)
  }

  const submit = (event: FormEvent) => {
    event.preventDefault()
    send()
  }

  const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
      event.preventDefault()
      send()
    }
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="gap-4 border-line bg-surface sm:max-w-lg">
        <DialogHeader className="space-y-1 pr-6">
          <DialogTitle className="flex items-center gap-2 text-sm">
            <MessageSquare className="size-4 text-ink-3" aria-hidden />
            Add a comment
          </DialogTitle>
          <DialogDescription className="text-xs">
            The agent reads this anchored to the exact part of the plan it is about.
          </DialogDescription>
        </DialogHeader>

        <div className="rounded-lg border border-line bg-sunken px-3 py-2">
          <p className="text-xs font-medium text-ink">{label}</p>
          {detail && <p className="mt-0.5 truncate text-2xs text-ink-3">{detail}</p>}
        </div>

        <form onSubmit={submit} className="space-y-3">
          <Textarea
            value={body}
            onChange={(event) => setBody(event.target.value)}
            onKeyDown={onKeyDown}
            rows={5}
            autoFocus
            placeholder="What needs to change, and why?"
            className="field-sizing-fixed max-h-64 resize-y bg-sunken text-sm"
          />

          {error ? <ErrorState error={error} /> : null}

          <div className="flex items-center gap-2">
            <Button type="submit" size="sm" disabled={pending || !body.trim()}>
              {pending ? 'Sending…' : 'Add comment'}
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={onClose}>
              Cancel
            </Button>
            <span className="ml-auto text-2xs text-ink-3">
              <kbd className="rounded border border-line bg-raised px-1 font-sans">⌘</kbd>
              <kbd className="ml-0.5 rounded border border-line bg-raised px-1 font-sans">↵</kbd> to
              send
            </span>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
