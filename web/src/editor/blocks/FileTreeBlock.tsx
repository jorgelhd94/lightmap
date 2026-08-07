import { ChevronDown, ChevronRight, File, Folder, FolderOpen } from 'lucide-react'
import { useState } from 'react'

import type { FileChange, FileTreeEntry, FileTreePayload } from '@/api/types'
import { cn } from '@/lib/utils'

const CHANGE: Record<FileChange, { badge: string; name: string; chip: string; count: string }> = {
  add: { badge: 'A', name: 'text-success', chip: 'bg-success-soft text-success', count: '+' },
  modify: { badge: 'M', name: 'text-contract', chip: 'bg-contract-soft text-contract', count: '~' },
  delete: { badge: 'D', name: 'text-danger', chip: 'bg-danger-soft text-danger', count: '−' },
}

interface Branch {
  name: string
  path: string
  children: Branch[]
  /** Only on a node an entry named; a folder invented from a path in between carries nothing. */
  entry?: FileTreeEntry
}

/** Folders come from the paths, so the agent never has to spell the hierarchy out. */
function toTree(entries: FileTreeEntry[], root: string): Branch[] {
  const top: Branch = { name: '', path: '', children: [] }

  for (const entry of entries) {
    let at = top
    entry.path.split('/').filter(Boolean).forEach((name, index, parts) => {
      const path = [at.path, name].filter(Boolean).join('/')
      let next = at.children.find((child) => child.name === name)
      if (!next) {
        next = { name, path, children: [] }
        at.children.push(next)
      }
      if (index === parts.length - 1) next.entry = entry
      at = next
    })
  }

  // The root is a node of the tree rather than a label above it, which is where the eye starts.
  return root ? [{ name: root, path: root, children: top.children }] : top.children
}

const isFolder = (branch: Branch) => branch.children.length > 0 || branch.entry?.kind === 'dir'

function Row({ branch, depth }: { branch: Branch; depth: number }) {
  const [open, setOpen] = useState(true)
  const folder = isFolder(branch)
  const change = branch.entry?.change ? CHANGE[branch.entry.change] : null

  return (
    <>
      <div
        className="flex items-center gap-1.5 py-[3px] pr-3 hover:bg-raised/40"
        style={{ paddingLeft: `${depth * 1.25 + 0.5}rem` }}
      >
        {folder ? (
          <button
            type="button"
            aria-label={`${open ? 'Collapse' : 'Expand'} ${branch.name}`}
            onClick={() => setOpen((was) => !was)}
            className="grid size-4 shrink-0 place-items-center text-ink-3 hover:text-ink-2"
          >
            {open ? <ChevronDown className="size-3.5" aria-hidden /> : <ChevronRight className="size-3.5" aria-hidden />}
          </button>
        ) : (
          <span className="size-4 shrink-0" />
        )}

        {folder ? (
          open ? (
            <FolderOpen className="size-4 shrink-0 text-ink-3" aria-hidden />
          ) : (
            <Folder className="size-4 shrink-0 text-ink-3" aria-hidden />
          )
        ) : (
          <File className="size-4 shrink-0 text-ink-3" aria-hidden />
        )}

        <span
          className={cn(
            'font-mono text-[0.8125rem]',
            folder ? 'font-semibold text-ink' : (change?.name ?? 'text-ink-2'),
          )}
        >
          {branch.name}
        </span>

        {change && (
          <span className={cn('shrink-0 rounded px-1 text-2xs font-semibold leading-4', change.chip)}>
            {change.badge}
          </span>
        )}

        {branch.entry?.note && (
          <span className="min-w-0 truncate text-2xs text-ink-3">{branch.entry.note}</span>
        )}
      </div>

      {open && branch.children.map((child) => <Row key={child.path} branch={child} depth={depth + 1} />)}
    </>
  )
}

/**
 * A short tree is the shape of the change at a glance; a long one is a page of reference the
 * reviewer scrolls past to reach the argument. Past this it opens on request.
 */
const ALWAYS_OPEN_UP_TO = 8

/** Where the change lands, as a shape rather than a list. */
export function FileTreeBlock({ payload }: { payload: FileTreePayload }) {
  const entries = payload.entries ?? []
  const files = entries.filter((entry) => entry.kind !== 'dir')
  const tally = (change: FileChange) => files.filter((entry) => entry.change === change).length

  const [open, setOpen] = useState(files.length <= ALWAYS_OPEN_UP_TO)

  return (
    <section className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      <header className="flex items-center justify-between border-b border-line px-1 py-1">
        <button
          type="button"
          aria-label={open ? 'Collapse the file tree' : 'Expand the file tree'}
          onClick={() => setOpen((was) => !was)}
          className="flex min-w-0 flex-1 items-center gap-1.5 rounded px-2 py-1 text-left text-2xs text-ink-3 transition-colors hover:text-ink-2"
        >
          {open ? (
            <ChevronDown className="size-3.5 shrink-0" aria-hidden />
          ) : (
            <ChevronRight className="size-3.5 shrink-0" aria-hidden />
          )}
          {files.length} {files.length === 1 ? 'file' : 'files'}
          {!open && payload.root && <span className="truncate font-mono">· {payload.root}</span>}
        </button>
        <span className="flex shrink-0 items-center gap-2 px-2 font-mono text-2xs">
          {(['add', 'modify', 'delete'] as FileChange[]).map((change) =>
            tally(change) > 0 ? (
              <span key={change} className={CHANGE[change].name}>
                {CHANGE[change].count}
                {tally(change)}
              </span>
            ) : null,
          )}
        </span>
      </header>

      {open && (
        <div className="py-1.5">
          {toTree(entries, payload.root ?? '').map((branch) => (
            <Row key={branch.path} branch={branch} depth={0} />
          ))}
        </div>
      )}
    </section>
  )
}
