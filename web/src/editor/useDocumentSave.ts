import type { JSONContent } from '@tiptap/core'
import { useCallback, useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useSavePlanDocument } from '@/api/queries'
import type { Plan } from '@/api/types'
import { toDocument } from '@/editor/toDocument'

const DEBOUNCE_MS = 1200

export type SaveState = 'idle' | 'dirty' | 'saving' | 'stale'

/**
 * Structural edits autosave; a 409 means someone else wrote while we were editing, and the only
 * honest response is to stop and say so rather than overwrite their work.
 */
export function useDocumentSave(plan: Plan) {
  const save = useSavePlanDocument(plan.id)
  const [state, setState] = useState<SaveState>('idle')
  const pending = useRef<JSONContent | null>(null)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const flush = useCallback(() => {
    const doc = pending.current
    pending.current = null
    if (!doc) return

    setState('saving')
    save.mutate(toDocument(plan, doc), {
      onSuccess: () => setState('idle'),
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
  }, [plan, save])

  const onStructureChange = useCallback(
    (doc: JSONContent) => {
      pending.current = doc
      setState('dirty')
      if (timer.current) clearTimeout(timer.current)
      timer.current = setTimeout(flush, DEBOUNCE_MS)
    },
    [flush],
  )

  useEffect(() => () => { if (timer.current) clearTimeout(timer.current) }, [])

  return { state, onStructureChange }
}
