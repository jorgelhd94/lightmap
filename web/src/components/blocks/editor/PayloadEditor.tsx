import { Braces, ListChecks, RotateCcw } from 'lucide-react'
import { useState, type ComponentType } from 'react'

import type { BlockFormProps } from '@/components/blocks/editor/forms/types'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'

interface PayloadEditorProps<T> {
  initial: T
  /** Omitted for block types that have no hand-written form yet. */
  Form?: ComponentType<BlockFormProps<T>>
  pending: boolean
  onSave: (payload: T) => void
  onCancel: () => void
}

// The JSON tab is always present: the server validates both paths through the
// same ValidateBlockPayload, so a form is an affordance, never the only way in.
export function PayloadEditor<T>({
  initial,
  Form,
  pending,
  onSave,
  onCancel,
}: PayloadEditorProps<T>) {
  const [draft, setDraft] = useState<T>(initial)
  const [json, setJson] = useState(() => JSON.stringify(initial, null, 2))
  const [jsonError, setJsonError] = useState<string | null>(null)
  const [tab, setTab] = useState(Form ? 'form' : 'json')

  const switchTab = (next: string) => {
    if (next === 'json') {
      setJson(JSON.stringify(draft, null, 2))
      setJsonError(null)
    }
    setTab(next)
  }

  const editJson = (text: string) => {
    setJson(text)
    try {
      setDraft(JSON.parse(text) as T)
      setJsonError(null)
    } catch (error) {
      setJsonError(error instanceof Error ? error.message : 'invalid JSON')
    }
  }

  const reset = () => {
    setDraft(initial)
    setJson(JSON.stringify(initial, null, 2))
    setJsonError(null)
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-hidden">
      <Tabs value={tab} onValueChange={switchTab} className="flex min-h-0 flex-1 flex-col">
        <TabsList className="shrink-0 self-start">
          {Form && (
            <TabsTrigger value="form" className="gap-1.5 text-xs">
              <ListChecks className="size-3.5" />
              Form
            </TabsTrigger>
          )}
          <TabsTrigger value="json" className="gap-1.5 text-xs">
            <Braces className="size-3.5" />
            JSON
          </TabsTrigger>
        </TabsList>

        {Form && (
          <TabsContent value="form" className="min-h-0 flex-1 overflow-y-auto px-0.5 pt-3">
            <Form value={draft} onChange={setDraft} />
          </TabsContent>
        )}

        <TabsContent value="json" className="min-h-0 flex-1 pt-3 data-[state=active]:flex">
          {/* field-sizing-fixed undoes the shadcn default, which grows the
              textarea to fit its content and would push it out of the dialog. */}
          <Textarea
            value={json}
            onChange={(event) => editJson(event.target.value)}
            spellCheck={false}
            aria-label="Block payload as JSON"
            aria-invalid={jsonError !== null}
            className="field-sizing-fixed h-full min-h-48 w-full resize-none overflow-auto bg-sunken font-mono text-xs leading-relaxed"
          />
        </TabsContent>
      </Tabs>

      {jsonError && (
        <p role="alert" className="shrink-0 text-xs text-danger">
          {jsonError}
        </p>
      )}

      <div className="flex shrink-0 items-center gap-2">
        <Button size="sm" disabled={pending || jsonError !== null} onClick={() => onSave(draft)}>
          {pending ? 'Saving…' : 'Save changes'}
        </Button>
        <Button variant="ghost" size="sm" onClick={onCancel}>
          Cancel
        </Button>
        <Button
          variant="ghost"
          size="sm"
          onClick={reset}
          className="ml-auto text-ink-3 hover:text-ink"
        >
          <RotateCcw className="size-3.5" />
          Revert
        </Button>
      </div>
    </div>
  )
}
