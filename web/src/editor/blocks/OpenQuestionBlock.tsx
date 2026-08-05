import { Check, Circle, CircleDot, Square, SquareCheck } from 'lucide-react'
import { useState } from 'react'

import type { OpenQuestionPayload, PlanQuestion } from '@/api/types'
import { cn } from '@/lib/utils'

const PLACEHOLDER = 'Add constraints, preferences, or a decision…'

interface OpenQuestionBlockProps {
  payload: OpenQuestionPayload
  /** Where this block's questions start counting, so numbering runs across the whole document. */
  firstNumber: number
  onAnswer: (questions: PlanQuestion[]) => void
  editable: boolean
}

/**
 * A set of questions, not one: everything the reviewer must decide about one part of the plan
 * arrives together. Answers go through the same document save as every other edit — the endpoint
 * that once wrote them bumped the revision on its own and skipped the change list with it.
 */
export function OpenQuestionBlock({ payload, firstNumber, onAnswer, editable }: OpenQuestionBlockProps) {
  const questions = payload.questions ?? []

  return (
    <section className="my-4 flex flex-col gap-5">
      {questions.map((question, index) => (
        <Question
          key={index}
          question={question}
          number={firstNumber + index}
          editable={editable}
          onAnswer={(given) =>
            onAnswer(questions.map((each, at) => (at === index ? { ...each, ...given } : each)))
          }
        />
      ))}
    </section>
  )
}

interface QuestionProps {
  question: PlanQuestion
  number: number
  onAnswer: (given: Pick<PlanQuestion, 'chosen' | 'answer'>) => void
  editable: boolean
}

function Question({ question, number, onAnswer, editable }: QuestionProps) {
  const answer = question.answer?.trim() ?? ''
  const options = question.options ?? []
  const chosen = question.chosen ?? []
  const multi = Boolean(question.multi)
  const answered = chosen.length > 0 || answer !== ''

  // Null means "whatever the answer says". It only holds a value while someone is typing.
  const [draft, setDraft] = useState<string | null>(null)
  const text = draft ?? answer
  const pending = draft !== null && draft.trim() !== answer

  const pick = (option: string) => {
    const already = chosen.includes(option)
    // One at a time unless the question says otherwise, and picking the picked one takes it back:
    // an answer the reviewer gave is theirs to withdraw. Stored in the order the agent listed
    // them, so two reviewers picking the same things produce the same payload.
    const next = multi
      ? chosen.filter((each) => each !== option).concat(already ? [] : [option])
      : already
        ? []
        : [option]
    onAnswer({ chosen: options.filter((each) => next.includes(each)), answer })
  }

  const write = (value: string) => {
    setDraft(null)
    onAnswer({ chosen, answer: value })
  }

  return (
    <div className="flex gap-3">
      <span
        className={cn(
          'grid size-6 shrink-0 place-items-center rounded-full border text-2xs font-semibold',
          answered ? 'border-success/40 bg-success-soft text-success' : 'border-line text-ink-3',
        )}
      >
        {answered ? <Check className="size-3.5" aria-label="Answered" /> : number}
      </span>

      <div className="flex min-w-0 flex-1 flex-col gap-2.5">
        <p className="text-doc font-semibold text-ink">
          {question.q}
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
              {option === question.recommended && (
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
    </div>
  )
}
