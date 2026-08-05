import { Columns2, FileDiff, Rows3 } from 'lucide-react'
import { useState } from 'react'

import type { DiffPayload } from '@/api/types'
import { Highlighted, languageOf } from '@/editor/highlight'
import { countChanges, parsePatch, splitRows, type DiffRow } from '@/editor/patch'
import { cn } from '@/lib/utils'

const ROW: Record<DiffRow['kind'], string> = {
  add: 'bg-success-soft',
  del: 'bg-danger-soft',
  meta: 'text-ink-3',
  context: '',
}

const SIGN: Record<DiffRow['kind'], string> = { add: '+', del: '-', meta: '', context: '' }

function Gutter({ value }: { value: number | null }) {
  return (
    <span className="w-10 shrink-0 select-none pr-2 text-right text-ink-3/70">{value ?? ''}</span>
  )
}

function Line({ row, language }: { row: DiffRow; language?: string }) {
  return (
    <>
      <span className={cn('w-4 shrink-0 select-none text-center', row.kind === 'add' ? 'text-success' : 'text-danger')}>
        {SIGN[row.kind]}
      </span>
      <span className="whitespace-pre">
        {row.kind === 'meta' ? row.text : <Highlighted code={row.text} language={language} />}
      </span>
    </>
  )
}

/** The change itself. Written by the agent, read by the reviewer — there is nothing to edit here. */
export function DiffBlock({ payload }: { payload: DiffPayload }) {
  const [split, setSplit] = useState(false)
  const rows = parsePatch(payload.patch ?? '')
  const { added, removed } = countChanges(rows)
  const language = languageOf(payload.filename ?? '')

  return (
    <section className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      <header className="flex items-center gap-2 border-b border-line px-3 py-2">
        <FileDiff className="size-3.5 shrink-0 text-ink-3" aria-hidden />
        <span className="min-w-0 flex-1 truncate font-mono text-2xs text-ink-2">{payload.filename}</span>
        <span className="shrink-0 font-mono text-2xs text-success">+{added}</span>
        <span className="shrink-0 font-mono text-2xs text-danger">−{removed}</span>

        <div className="ml-2 flex shrink-0 items-center gap-0.5 rounded border border-line p-0.5">
          {[
            { on: false, label: 'Unified', icon: Rows3 },
            { on: true, label: 'Split', icon: Columns2 },
          ].map((mode) => (
            <button
              key={mode.label}
              type="button"
              aria-pressed={split === mode.on}
              onClick={() => setSplit(mode.on)}
              className={cn(
                'flex items-center gap-1 rounded px-1.5 py-0.5 text-2xs transition-colors',
                split === mode.on ? 'bg-raised text-ink' : 'text-ink-3 hover:text-ink-2',
              )}
            >
              <mode.icon className="size-3" aria-hidden />
              {mode.label}
            </button>
          ))}
        </div>
      </header>

      <div className="overflow-x-auto font-mono text-[0.8125rem] leading-[1.6]">
        {split
          ? splitRows(rows).map((pair, index) => (
              <div key={index} className="flex min-w-fit">
                <div className={cn('flex min-w-0 flex-1 px-2', pair.left ? ROW[pair.left.kind] : 'bg-sunken')}>
                  {pair.left && <Gutter value={pair.left.oldNo} />}
                  {pair.left && <Line row={pair.left} language={language} />}
                </div>
                <div className={cn('flex min-w-0 flex-1 border-l border-line px-2', pair.right ? ROW[pair.right.kind] : 'bg-sunken')}>
                  {pair.right && <Gutter value={pair.right.newNo} />}
                  {pair.right && <Line row={pair.right} language={language} />}
                </div>
              </div>
            ))
          : rows.map((row, index) => (
              <div key={index} className={cn('flex min-w-fit px-2', ROW[row.kind])}>
                <Gutter value={row.oldNo} />
                <Gutter value={row.newNo} />
                <Line row={row} language={language} />
              </div>
            ))}
      </div>
    </section>
  )
}
