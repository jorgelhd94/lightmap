import { Check, Circle, CircleDot, Square, SquareCheck } from 'lucide-react'
import { useState } from 'react'

import type { OpenQuestionPayload } from '@/api/types'
import { cn } from '@/lib/utils'

const PLACEHOLDER = 'Add constraints, preferences, or a decision…'

interface OpenQuestionBlockProps {
  payload: OpenQuestionPayload
  /** Its place among the plan's open questions, derived on every read like every other order. */
  index: number
  onAnswer: (answer: Pick<OpenQuestionPayload, 'chosen' | 'answer'>) => void
  editable: boolean
}

/**
 * The one block the reviewer answers rather than reads. The answer goes through the same
 * document save as every other edit — the dedicated endpoint bumps the revision on its own,
 * which would leave the open document a revision behind and the next save refused.
 */
export function OpenQuestionBlock({ payload, index, onAnswer, editable }: OpenQuestionBlockProps) {
  const answer = payload.answer?.trim() ?? ''
  const options = payload.options ?? []
  const chosen = payload.chosen ?? []
  const multi = Boolean(payload.multi)
  const answered = chosen.length > 0 || answer !== ''

  // Null means "whatever the answer says". It only holds a value while someone is typing.
  const [draft, setDraft] = useState<string | null>(null)
  const text = draft ?? answer
  const pending = draft !== null && draft.trim() !== answer

  const pick = (option: string) => {
    const already = chosen.includes(option)
    // One at a time unless the question says otherwise, and picking the picked one takes it back:
    // an answer the reviewer gave is theirs to withdraw.
    const next = multi
      ? chosen.filter((each) => each !== option).concat(already ? [] : [option])
      : already
        ? []
        : [option]
    onAnswer({ chosen: options.filter((option) => next.includes(option)), answer })
  }

  const write = (value: string) => {
    setDraft(null)
    onAnswer({ chosen, answer: value })
  }

  return (
    <section className="my-4 flex gap-3">
      <span
        className={cn(
          'grid size-6 shrink-0 place-items-center rounded-full border text-2xs font-semibold',
          answered ? 'border-success/40 bg-success-soft text-success' : 'border-line text-ink-3',
        )}
      >
        {answered ? <Check className="size-3.5" aria-label="Answered" /> : index}
      </span>

      <div className="flex min-w-0 flex-1 flex-col gap-2.5">
        <p className="text-doc font-semibold text-ink">
          {payload.q}
          {multi && <span className="ml-2 text-2xs font-normal text-ink-3">choose several</span>}
        </p>

        {options.map((option) => {
          const picked = chosen.includes(option)
          const Mark = multi ? (picked ? SquareCheck : Square) : picked ? CircleDot : Circle
          return (
            <button
              key={option}
              type="button"
              role={multi ? 'checkbox' : 'radio'}
              aria-checked={picked}
              disabled={!editable}
              onClick={() => pick(option)}
              className={cn(
                'flex items-center gap-2.5 rounded-md border px-3 py-2 text-left text-doc transition-colors',
                picked
                  ? 'border-success/40 bg-success-soft text-ink'
                  : 'border-line text-ink-2 enabled:hover:border-line-strong enabled:hover:text-ink',
              )}
            >
              <Mark className={cn('size-4 shrink-0', picked ? 'text-success' : 'text-ink-3')} aria-hidden />
              <span className="min-w-0 flex-1">{option}</span>
              {option === payload.recommended && (
                <span className="shrink-0 rounded bg-question-soft px-1.5 py-0.5 text-2xs font-semibold text-question">
                  Recommended
                </span>
              )}
            </button>
          )
        })}

        {/* Always offered, options or not: the reviewer may be answering something nobody listed. */}
        <div className="flex flex-col gap-2">
          <textarea
            value={text}
            disabled={!editable}
            onChange={(event) => setDraft(event.target.value)}
            onBlur={() => pending && write(text.trim())}
            placeholder={options.length > 0 ? 'Or answer in your own words…' : PLACEHOLDER}
            rows={options.length > 0 ? 2 : 3}
            className="w-full resize-y rounded-md border border-line bg-canvas px-3 py-2 text-doc text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
          />
          {pending && (
            <button
              type="button"
              onClick={() => write(text.trim())}
              className="w-fit rounded-md border border-line bg-raised px-2.5 py-1 text-2xs text-ink-2 transition-colors hover:text-ink"
            >
              Save answer
            </button>
          )}
        </div>
      </div>
    </section>
  )
}
