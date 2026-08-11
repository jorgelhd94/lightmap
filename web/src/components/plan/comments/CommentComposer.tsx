import { useEffect, useRef, useState } from 'react'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** The domain's cap, enforced here so the save cannot fail on length. */
const MAX = 8000

interface CommentComposerProps {
  initial?: string
  placeholder?: string
  submitLabel: string
  pending: boolean
  autoFocus?: boolean
  /** Resolving may say nothing: withdrawing your own remark has nothing to report. */
  allowEmpty?: boolean
  className?: string
  onSubmit: (body: string) => void
  onCancel?: () => void
}

export function CommentComposer({
  initial = '',
  placeholder = 'Leave a comment…',
  submitLabel,
  pending,
  autoFocus = true,
  allowEmpty = false,
  className,
  onSubmit,
  onCancel,
}: CommentComposerProps) {
  const [body, setBody] = useState(initial)
  const ref = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    if (autoFocus) ref.current?.focus()
  }, [autoFocus])

  const ready = (allowEmpty || body.trim() !== '') && !pending

  return (
    <div className={cn('flex flex-col gap-2', className)}>
      <textarea
        ref={ref}
        value={body}
        rows={3}
        maxLength={MAX}
        placeholder={placeholder}
        disabled={pending}
        onChange={(event) => setBody(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Escape') onCancel?.()
          // Enter alone makes a line: a comment is prose and often more than one.
          if (event.key === 'Enter' && (event.metaKey || event.ctrlKey) && ready) {
            event.preventDefault()
            onSubmit(body.trim())
          }
        }}
        className="w-full resize-y rounded-md border border-line bg-canvas px-2.5 py-2 text-doc text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
      />

      <div className="flex items-center gap-2">
        <Button size="xs" disabled={!ready} onClick={() => onSubmit(body.trim())}>
          {submitLabel}
        </Button>
        {onCancel && (
          <Button size="xs" variant="ghost" disabled={pending} onClick={onCancel}>
            Cancel
          </Button>
        )}
        <span className="ml-auto text-2xs text-ink-3">⌘↵</span>
      </div>
    </div>
  )
}
