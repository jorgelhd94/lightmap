import { Plus, Trash2 } from 'lucide-react'

import type { OpenQuestionPayload } from '@/api/types'
import { FieldRow } from '@/components/blocks/editor/forms/FieldRow'
import type { BlockFormProps } from '@/components/blocks/editor/forms/types'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { cn } from '@/lib/utils'

export function OpenQuestionForm({ value, onChange }: BlockFormProps<OpenQuestionPayload>) {
  const options = value.options ?? []

  const setOptions = (next: string[]) => {
    // The server rejects a `recommended` that is not one of `options`, so drop
    // it here rather than let the reviewer discover that on save.
    const recommended = value.recommended && next.includes(value.recommended)
      ? value.recommended
      : undefined
    onChange({ ...value, options: next, recommended })
  }

  return (
    <div className="space-y-4">
      <FieldRow label="Question" htmlFor="question-q" hint="Markdown is rendered.">
        <Textarea
          id="question-q"
          rows={3}
          value={value.q}
          onChange={(event) => onChange({ ...value, q: event.target.value })}
          className="resize-y bg-sunken text-sm"
        />
      </FieldRow>

      <FieldRow label="Options" hint="Click the star to mark the one the agent recommends.">
        <div className="space-y-2">
          {options.map((option, index) => (
            <div key={index} className="flex items-center gap-2">
              <button
                type="button"
                aria-pressed={value.recommended === option}
                onClick={() =>
                  onChange({
                    ...value,
                    recommended: value.recommended === option ? undefined : option,
                  })
                }
                className={cn(
                  'shrink-0 rounded-md border px-2 py-1 text-2xs font-medium transition-colors',
                  value.recommended === option
                    ? 'border-success/40 bg-success-soft text-success'
                    : 'border-line bg-sunken text-ink-3 hover:text-ink-2',
                )}
              >
                {value.recommended === option ? 'Recommended' : 'Mark'}
              </button>

              <Input
                value={option}
                onChange={(event) => {
                  const next = [...options]
                  next[index] = event.target.value
                  setOptions(next)
                }}
                className="bg-sunken"
              />

              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="size-8 shrink-0 text-ink-3 hover:text-danger"
                onClick={() => setOptions(options.filter((_, at) => at !== index))}
              >
                <Trash2 className="size-3.5" />
                <span className="sr-only">Remove option</span>
              </Button>
            </div>
          ))}

          <Button
            type="button"
            variant="outline"
            size="sm"
            className="h-7"
            onClick={() => setOptions([...options, ''])}
          >
            <Plus className="size-3.5" />
            Add option
          </Button>
        </div>
      </FieldRow>

      <FieldRow
        label="Answer"
        htmlFor="question-answer"
        hint="Usually left to the reviewer through the question block itself."
      >
        <Input
          id="question-answer"
          value={value.answer ?? ''}
          onChange={(event) => onChange({ ...value, answer: event.target.value })}
          className="bg-sunken"
        />
      </FieldRow>
    </div>
  )
}
