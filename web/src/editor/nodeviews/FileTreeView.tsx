import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'
import { File, Folder, Plus, X } from 'lucide-react'
import { useEffect, useRef } from 'react'

import type { FileTreeEntry } from '@/api/types'

const entriesOf = (value: unknown): FileTreeEntry[] =>
  Array.isArray(value)
    ? value.map((entry) => ({
        path: String((entry as FileTreeEntry)?.path ?? ''),
        kind: (entry as FileTreeEntry)?.kind === 'dir' ? 'dir' : 'file',
        note: String((entry as FileTreeEntry)?.note ?? ''),
      }))
    : []

/** The shape of what lands: a root, then a path per line with the note that explains it. */
export function FileTreeView({ node, updateAttributes }: NodeViewProps) {
  const entries = entriesOf(node.attrs.entries)
  const rows = entries.length > 0 ? entries : [{ path: '', kind: 'file' as const, note: '' }]
  const paths = useRef<(HTMLInputElement | null)[]>([])

  // Asked for during a keystroke, granted after the render that creates the row — a frame is not
  // enough, the new input does not exist yet.
  const wanted = useRef<number | null>(null)
  useEffect(() => {
    if (wanted.current === null) return
    paths.current[wanted.current]?.focus()
    wanted.current = null
  })

  const write = (next: FileTreeEntry[]) => updateAttributes({ entries: next })
  const patch = (index: number, change: Partial<FileTreeEntry>) =>
    write(rows.map((entry, at) => (at === index ? { ...entry, ...change } : entry)))

  const onKeyDown = (index: number) => (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault()
      const next = [...rows]
      next.splice(index + 1, 0, { path: '', kind: 'file', note: '' })
      write(next)
      wanted.current = index + 1
      return
    }
    if (event.key === 'Backspace' && rows[index]?.path === '' && rows.length > 1) {
      event.preventDefault()
      write(rows.filter((_, at) => at !== index))
      wanted.current = Math.max(0, index - 1)
    }
  }

  return (
    <NodeViewWrapper
      as="section"
      data-file-tree=""
      contentEditable={false}
      className="my-3.5 rounded-lg border border-line bg-sunken px-4 py-3"
    >
      <input
        value={String(node.attrs.root ?? '')}
        onChange={(event) => updateAttributes({ root: event.target.value })}
        placeholder="Root, such as internal (optional)"
        aria-label="Tree root"
        className="mb-2 w-full bg-transparent font-mono text-[0.8125rem] text-ink-2 outline-none placeholder:font-sans placeholder:text-ink-3"
      />

      <div className="flex flex-col gap-0.5 border-l border-line pl-3">
        {rows.map((entry, index) => (
          <div key={index} className="group/row flex items-center gap-2">
            <button
              type="button"
              aria-label={`Entry ${index + 1} is a ${entry.kind}`}
              onClick={() => patch(index, { kind: entry.kind === 'dir' ? 'file' : 'dir' })}
              className="grid size-5 shrink-0 place-items-center rounded text-ink-3 transition-colors hover:bg-raised hover:text-ink-2"
            >
              {entry.kind === 'dir' ? <Folder className="size-3.5" aria-hidden /> : <File className="size-3.5" aria-hidden />}
            </button>

            <input
              ref={(el) => {
                paths.current[index] = el
              }}
              value={entry.path}
              onChange={(event) => patch(index, { path: event.target.value })}
              onKeyDown={onKeyDown(index)}
              placeholder="domain/account.go"
              aria-label={`Entry ${index + 1} path`}
              className="min-w-0 flex-1 bg-transparent font-mono text-[0.8125rem] text-ink outline-none placeholder:font-sans placeholder:text-ink-3"
            />

            <input
              value={entry.note ?? ''}
              onChange={(event) => patch(index, { note: event.target.value })}
              placeholder="what it is for"
              aria-label={`Entry ${index + 1} note`}
              className="w-44 shrink-0 bg-transparent text-2xs text-ink-3 outline-none placeholder:text-ink-3/60"
            />

            {rows.length > 1 && (
              <button
                type="button"
                aria-label={`Remove entry ${index + 1}`}
                onClick={() => write(rows.filter((_, at) => at !== index))}
                className="grid size-5 shrink-0 place-items-center rounded text-ink-3 opacity-0 transition hover:bg-raised hover:text-ink-2 group-hover/row:opacity-100"
              >
                <X className="size-3.5" aria-hidden />
              </button>
            )}
          </div>
        ))}

        <button
          type="button"
          onClick={() => write([...rows, { path: '', kind: 'file', note: '' }])}
          className="mt-0.5 flex w-fit items-center gap-1 rounded text-2xs text-ink-3 transition-colors hover:text-ink-2"
        >
          <Plus className="size-3" aria-hidden />
          Add
        </button>
      </div>
    </NodeViewWrapper>
  )
}
