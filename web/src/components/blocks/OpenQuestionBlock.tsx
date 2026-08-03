import { CircleCheckBig, Circle, Sparkles } from 'lucide-react'
import { useState, type KeyboardEvent } from 'react'

import type { OpenQuestionPayload } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

interface OpenQuestionBlockProps {
  payload: OpenQuestionPayload
  blockId?: string
  canAnswer?: boolean
  pending?: boolean
  onAnswer?: (blockId: string, answer: string) => void
}

export function OpenQuestionBlock({
  payload,
  blockId,
  canAnswer = false,
  pending = false,
  onAnswer,
}: OpenQuestionBlockProps) {
  const options = payload.options ?? []
  const [selected, setSelected] = useState<string | null>(payload.answer ?? null)
  const [writeIn, setWriteIn] = useState('')

  const interactive = canAnswer && Boolean(blockId) && Boolean(onAnswer)
  const chosen = writeIn.trim() || selected || ''
  const changed = chosen !== '' && chosen !== (payload.answer ?? '')

  const submit = () => {
    if (blockId && onAnswer && chosen) onAnswer(blockId, chosen)
  }

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key !== 'Enter' || pending || !changed) return
    event.preventDefault()
    submit()
  }

  return (
    <div className="space-y-3">
      <Markdown className="text-sm font-medium text-ink">{payload.q}</Markdown>

      {options.length > 0 && (
        <ul className="space-y-1.5">
          {options.map((option) => {
            const active = (writeIn.trim() ? '' : selected) === option
            return (
              <li key={option}>
                <button
                  type="button"
                  disabled={!interactive}
                  onClick={() => {
                    setSelected(option)
                    setWriteIn('')
                  }}
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-lg border px-3 py-2 text-left transition-colors',
                    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                    active
                      ? 'border-brand/50 bg-brand-soft'
                      : 'border-line bg-sunken hover:border-line-strong',
                    !interactive && 'cursor-default',
                  )}
                >
                  {active ? (
                    <CircleCheckBig className="size-4 shrink-0 text-brand-hi" aria-hidden />
                  ) : (
                    <Circle className="size-4 shrink-0 text-ink-3" aria-hidden />
                  )}
                  <span className="min-w-0 flex-1 text-sm text-ink">{option}</span>
                  {payload.recommended === option && (
                    <span className="inline-flex shrink-0 items-center gap-1 rounded border border-success/25 bg-success-soft px-1.5 py-0.5 text-2xs font-medium text-success">
                      <Sparkles className="size-2.5" aria-hidden />
                      Recommended
                    </span>
                  )}
                </button>
              </li>
            )
          })}
        </ul>
      )}

      {interactive && (
        <div className="flex items-center gap-2">
          <Input
            value={writeIn}
            onChange={(event) => setWriteIn(event.target.value)}
            onKeyDown={onKeyDown}
            placeholder={options.length > 0 ? 'Or type your own answer' : 'Type your answer'}
            className="h-8 bg-sunken text-sm"
          />
          <Button size="sm" className="h-8" disabled={pending || !changed} onClick={submit}>
            {pending ? 'Saving…' : 'Answer'}
          </Button>
        </div>
      )}

      {payload.answer ? (
        <p className="flex items-center gap-1.5 rounded-md border border-success/25 bg-success-soft px-2.5 py-1.5 text-xs text-ink-2">
          <CircleCheckBig className="size-3.5 shrink-0 text-success" aria-hidden />
          <span className="font-medium text-success">Answered:</span> {payload.answer}
        </p>
      ) : (
        !interactive && <p className="text-2xs text-question">Waiting on a decision.</p>
      )}
    </div>
  )
}
