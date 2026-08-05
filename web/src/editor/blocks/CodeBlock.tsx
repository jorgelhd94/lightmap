import type { CodePayload } from '@/api/types'
import { Highlighted } from '@/editor/highlight'
import { cn } from '@/lib/utils'

/**
 * The number column sticks to the left edge: a long line scrolls under it rather than carrying
 * it off the screen, which is the only way the numbers stay useful on wide code.
 */
function Gutter({ children, tinted }: { children?: number | string; tinted?: boolean }) {
  return (
    <span
      className={cn(
        'sticky left-0 z-10 shrink-0 select-none px-3 text-right tabular-nums text-ink-3/70',
        tinted ? 'bg-question-soft' : 'bg-sunken',
      )}
      // Room for the digits plus the padding, which border-box would otherwise eat into.
      style={{ minWidth: '3.25rem' }}
    >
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

      <div className="overflow-x-auto py-2 font-mono text-[0.8125rem] leading-[1.7]">
        {lines.map((line, index) => {
          const note = notes.get(index + 1)
          return (
            <div key={index} className={note ? 'bg-question-soft' : undefined}>
              <div className="flex w-max min-w-full">
                <Gutter tinted={Boolean(note)}>{index + 1}</Gutter>
                <span className="whitespace-pre pr-4">
                  <Highlighted code={line} language={payload.language} />
                </span>
              </div>
              {note && (
                <div className="flex w-max min-w-full pb-1">
                  <Gutter tinted />
                  <span className="whitespace-pre pr-4 text-2xs text-question">{note}</span>
                </div>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
