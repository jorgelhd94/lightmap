import { useEffect, useState } from 'react'
import { toast } from 'sonner'

import { fetchPlanMarkdown } from '@/api/client'
import { useSavePlanMarkdown } from '@/api/queries'
import { ErrorState, Spinner } from '@/components/common/States'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'

interface PlanMarkdownEditorProps {
  planId: string
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function PlanMarkdownEditor({ planId, open, onOpenChange }: PlanMarkdownEditorProps) {
  const [original, setOriginal] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [loadError, setLoadError] = useState<unknown>(null)
  const save = useSavePlanMarkdown(planId)

  useEffect(() => {
    if (!open) return
    let cancelled = false

    setOriginal(null)
    setLoadError(null)
    save.reset()
    fetchPlanMarkdown(planId)
      .then((markdown) => {
        if (cancelled) return
        setOriginal(markdown)
        setDraft(markdown)
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoadError(error)
      })

    return () => {
      cancelled = true
    }
    // save is a stable mutation object; re-running on it would refetch on every keystroke.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, planId])

  const dirty = original !== null && draft !== original

  const submit = () =>
    save.mutate(draft, {
      onSuccess: () => {
        onOpenChange(false)
        toast.success('Plan updated')
      },
    })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex h-[85vh] max-h-[85vh] w-[min(72rem,95vw)] max-w-none flex-col gap-3 border-line bg-surface sm:max-w-none">
        <DialogHeader>
          <DialogTitle className="text-base">Edit as markdown</DialogTitle>
          <DialogDescription className="text-xs">
            The document the export writes. Keep the{' '}
            <code className="rounded bg-sunken px-1 py-0.5 font-mono">&lt;!-- lightmap … --&gt;</code>{' '}
            lines: they are what tells a step or a block apart from a new one. Prose you add
            outside a block becomes a note.
          </DialogDescription>
        </DialogHeader>

        {loadError ? (
          <ErrorState error={loadError} />
        ) : original === null ? (
          <Spinner label="Loading the document…" />
        ) : (
          <Textarea
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            spellCheck={false}
            className="min-h-0 flex-1 resize-none bg-sunken font-mono text-xs leading-relaxed"
          />
        )}

        {save.error ? <ErrorState error={save.error} /> : null}

        <DialogFooter className="sm:justify-between">
          <span className="text-2xs text-ink-3">
            {dirty ? 'Unsaved changes' : 'No changes yet'}
          </span>
          <div className="flex gap-2">
            <Button variant="ghost" onClick={() => onOpenChange(false)} disabled={save.isPending}>
              Cancel
            </Button>
            <Button onClick={submit} disabled={!dirty || save.isPending}>
              {save.isPending ? 'Saving…' : 'Save'}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
