import type { JSONContent } from '@tiptap/core'
import type { Editor } from '@tiptap/react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'

import { ApiError, type PlanDocumentBody } from '@/api/client'
import { useSavePlanDocument } from '@/api/queries'
import type { Plan } from '@/api/types'
import { toWire } from '@/editor/document'
import { syncIds } from '@/editor/syncIds'

const DEBOUNCE_MS = 1200

export type SaveState = 'idle' | 'dirty' | 'saving' | 'stale'

/**
 * A 409 means someone else wrote while this document was open. Stopping and saying so is the only
 * honest answer; overwriting their work silently is what a review tool must never do.
 */
export function useDocumentSave(plan: Plan, editor: () => Editor | null) {
  const save = useSavePlanDocument(plan.id)
  const [state, setState] = useState<SaveState>('idle')
  const latest = useRef(plan)
  latest.current = plan
  // The revision the blocks in the editor were built from. plan.revision moves on every refetch,
  // and this must not follow it: the document is only rebuilt when the view remounts, so tracking
  // the newest number would hand a stale document a valid-looking claim on the server's state.
  const documentRevision = useRef(plan.revision)
  const pending = useRef<JSONContent | null>(null)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const flush = useCallback(() => {
    const doc = pending.current
    pending.current = null
    if (!doc) return

    // ProseMirror normalises the document as it parses it, so simply opening a plan produces an
    // update. Sending it would bump the revision and re-validate blocks nobody touched, which
    // turns reading a plan into a write that can fail.
    const body = toWire(latest.current, doc, documentRevision.current)
    if (!changesAnything(body, latest.current)) {
      setState('idle')
      return
    }

    setState('saving')
    save.mutate(body, {
      onSuccess: (saved) => {
        documentRevision.current = saved.revision
        const instance = editor()
        if (instance) syncIds(instance, saved)
        setState('idle')
      },
      onError: (error) => {
        if (error instanceof ApiError && error.status === 409) {
          setState('stale')
          toast.error('The plan changed while you were editing. Reload to see it.')
          return
        }
        setState('dirty')
        toast.error(error instanceof Error ? error.message : 'Could not save')
      },
    })
  }, [save, editor])

  const onChange = useCallback(
    (doc: JSONContent) => {
      pending.current = doc
      setState('dirty')
      if (timer.current) clearTimeout(timer.current)
      timer.current = setTimeout(flush, DEBOUNCE_MS)
    },
    [flush],
  )

  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current)
    },
    [],
  )

  // A getter, not the number: the page compares it against every refetch, not against the render
  // this hook happened to run in.
  return { state, onChange, documentRevision: () => documentRevision.current }
}

/** Compares what would go on the wire against what came off it: same ids, types and payloads. */
function changesAnything(body: PlanDocumentBody, plan: Plan): boolean {
  if (body.blocks.length !== plan.blocks.length) return true
  return body.blocks.some((block, i) => {
    const was = plan.blocks[i]
    return (
      block.id !== was?.id ||
      block.type !== was.type ||
      JSON.stringify(block.payload) !== JSON.stringify(was.payload)
    )
  })
}
