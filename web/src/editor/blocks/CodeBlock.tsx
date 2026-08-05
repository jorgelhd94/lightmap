import type { CodePayload } from '@/api/types'
import { Highlighted } from '@/editor/highlight'

/** Room for the digits plus the padding, which border-box would otherwise eat into. */
function Gutter({ children }: { children?: number | string }) {
  return (
    <span className="w-13 shrink-0 select-none px-3 text-right tabular-nums text-ink-3/70">
      {children}
    </span>
  )
}

/** A snippet, with the lines that matter called out beside them. */
export function CodeBlock({ payload }: { payload: CodePayload }) {
  const lines = (payload.content ?? '').split('\n')
  const notes = new Map((payload.annotations ?? []).map((note) => [note.line, note.note]))

  return (
    <section className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      {(payload.filename || payload.language) && (
        <header className="flex items-center gap-2 border-b border-line px-4 py-2">
          <span className="min-w-0 flex-1 truncate font-mono text-2xs text-ink-2">{payload.filename}</span>
          <span className="shrink-0 text-2xs uppercase tracking-wider text-ink-3">{payload.language}</span>
        </header>
      )}

      {/* A snippet is read, not scrolled: a long line wraps, and the flex gutter puts the
          continuation under the code rather than under the number. */}
      <div className="py-2 font-mono text-[0.8125rem] leading-[1.7]">
        {lines.map((line, index) => {
          const note = notes.get(index + 1)
          return (
            <div key={index} className={note ? 'bg-question-soft' : undefined}>
              <div className="flex items-start">
                <Gutter>{index + 1}</Gutter>
                <span className="min-w-0 flex-1 whitespace-pre-wrap break-words pr-4">
                  <Highlighted code={line} language={payload.language} />
                </span>
              </div>
              {note && (
                <div className="flex items-start pb-1">
                  <Gutter />
                  <span className="min-w-0 flex-1 pr-4 text-2xs text-question">{note}</span>
                </div>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
