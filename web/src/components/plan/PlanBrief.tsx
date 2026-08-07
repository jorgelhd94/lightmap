import { Clock, FileDiff, HelpCircle, Route, Table2 } from 'lucide-react'

import type { PlanBlock } from '@/api/types'
import { briefIsEmpty, planBrief } from '@/lib/brief'
import { TONE_META } from '@/lib/callout'
import { cn } from '@/lib/utils'

interface PlanBriefProps {
  blocks: PlanBlock[]
  /** Jumps to the open questions, which are the only thing the reviewer has to answer. */
  onJumpToQuestions: () => void
}

/**
 * What the reviewer is approving, before the document that explains it. A reviewer scans a plan
 * for seconds before deciding whether to trust it, and reads perhaps a fifth of the words — so
 * the shape of the change goes above the fold and the argument stays below it.
 *
 * Everything here is derived from the blocks on every render, never stored: a stored summary is
 * free to disagree with the document it summarises.
 */
export function PlanBrief({ blocks, onJumpToQuestions }: PlanBriefProps) {
  const brief = planBrief(blocks)
  if (briefIsEmpty(brief)) return null

  const { files } = brief
  const touches = [
    files.total > 0 && `${files.total} file${files.total === 1 ? '' : 's'}`,
    brief.endpoints.length > 0 &&
      `${brief.endpoints.length} endpoint${brief.endpoints.length === 1 ? '' : 's'}`,
    brief.models.length > 0 && `${brief.models.length} table${brief.models.length === 1 ? '' : 's'}`,
  ].filter(Boolean) as string[]

  return (
    <section
      aria-label="What this plan changes"
      className="mt-6 flex flex-col gap-3 rounded-lg border border-line bg-surface p-4"
    >
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-2xs text-ink-3">
        {touches.length > 0 && (
          <span className="inline-flex items-center gap-1.5">
            <FileDiff className="size-3.5" aria-hidden />
            Touches {touches.join(' · ')}
            {files.total > 0 && (
              <span className="font-mono">
                {files.added > 0 && <span className="text-success"> +{files.added}</span>}
                {files.modified > 0 && <span className="text-flow"> ~{files.modified}</span>}
                {files.deleted > 0 && <span className="text-danger"> −{files.deleted}</span>}
              </span>
            )}
          </span>
        )}
        <span className="inline-flex items-center gap-1.5">
          <Clock className="size-3.5" aria-hidden />
          {brief.readingMinutes} min to read
        </span>
      </div>

      {brief.decisions.length > 0 && (
        <ul className="flex flex-col gap-1">
          {brief.decisions.map((decision, i) => (
            <li key={i} className="flex items-start gap-2 text-doc text-ink">
              <span aria-hidden className="mt-1.5 size-1.5 shrink-0 rounded-full bg-brand" />
              <span className="min-w-0">{decision}</span>
            </li>
          ))}
        </ul>
      )}

      {(brief.alerts.length > 0 || brief.questions > 0) && (
        <div className="flex flex-wrap items-center gap-2">
          {brief.alerts.map((alert, i) => {
            const meta = TONE_META[alert.tone]
            return (
              <span
                key={i}
                className={cn(
                  'inline-flex max-w-full items-center gap-1.5 rounded-md px-2 py-1 text-2xs',
                  meta.panel,
                  meta.text,
                )}
              >
                <meta.icon className="size-3.5 shrink-0" aria-hidden />
                <span className="truncate">{alert.text}</span>
              </span>
            )
          })}

          {brief.questions > 0 && (
            <button
              type="button"
              onClick={onJumpToQuestions}
              className="inline-flex items-center gap-1.5 rounded-md border border-question/40 bg-question-soft px-2 py-1 text-2xs font-medium text-question transition-colors hover:border-question/70"
            >
              <HelpCircle className="size-3.5" aria-hidden />
              {brief.questions} question{brief.questions === 1 ? '' : 's'} for you
            </button>
          )}
        </div>
      )}

      {(brief.endpoints.length > 0 || brief.models.length > 0) && (
        <div className="flex flex-wrap gap-x-4 gap-y-1 border-t border-line pt-2.5 font-mono text-2xs text-ink-3">
          {brief.endpoints.map((endpoint) => (
            <span key={endpoint} className="inline-flex items-center gap-1.5">
              <Route className="size-3 shrink-0" aria-hidden />
              {endpoint}
            </span>
          ))}
          {brief.models.map((model) => (
            <span key={model} className="inline-flex items-center gap-1.5">
              <Table2 className="size-3 shrink-0" aria-hidden />
              {model}
            </span>
          ))}
        </div>
      )}
    </section>
  )
}
