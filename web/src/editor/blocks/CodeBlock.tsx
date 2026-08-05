import type { CodePayload } from '@/api/types'
import { Highlighted } from '@/editor/highlight'

/** A snippet, with the lines that matter called out beside them. */
export function CodeBlock({ payload }: { payload: CodePayload }) {
  const lines = (payload.content ?? '').split('\n')
  const notes = new Map((payload.annotations ?? []).map((note) => [note.line, note.note]))
  const gutter = String(lines.length).length

  return (
    <section className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      {(payload.filename || payload.language) && (
        <header className="flex items-center gap-2 border-b border-line px-3 py-2">
          <span className="min-w-0 flex-1 truncate font-mono text-2xs text-ink-2">{payload.filename}</span>
          <span className="shrink-0 text-2xs uppercase tracking-wider text-ink-3">{payload.language}</span>
        </header>
      )}

      <div className="overflow-x-auto py-2 font-mono text-[0.8125rem] leading-[1.65]">
        {lines.map((line, index) => {
          const note = notes.get(index + 1)
          return (
            <div key={index} className={note ? 'bg-question-soft' : ''}>
              <div className="flex min-w-fit px-3">
                <span
                  className="shrink-0 select-none pr-3 text-right text-ink-3/70"
                  style={{ width: `${gutter + 1}ch` }}
                >
                  {index + 1}
                </span>
                <span className="whitespace-pre">
                  <Highlighted code={line} language={payload.language} />
                </span>
              </div>
              {note && (
                <div className="flex min-w-fit px-3 pb-0.5">
                  <span className="shrink-0" style={{ width: `${gutter + 1}ch` }} />
                  <span className="pl-3 text-2xs text-question">{note}</span>
                </div>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
