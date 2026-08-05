import { ChevronDown, ChevronRight, File, Folder } from 'lucide-react'
import { useState } from 'react'

import type { FileTreeEntry, FileTreePayload } from '@/api/types'

interface Branch {
  name: string
  path: string
  children: Branch[]
  /** Set only on a leaf that came from an entry, so a folder invented by a path carries no note. */
  entry?: FileTreeEntry
}

/** Folders are derived from the paths, so the agent never has to spell the hierarchy out. */
function toTree(entries: FileTreeEntry[]): Branch[] {
  const root: Branch = { name: '', path: '', children: [] }

  for (const entry of entries) {
    const parts = entry.path.split('/').filter(Boolean)
    let at = root
    parts.forEach((name, index) => {
      const last = index === parts.length - 1
      const path = [at.path, name].filter(Boolean).join('/')
      let next = at.children.find((child) => child.name === name)
      if (!next) {
        next = { name, path, children: [] }
        at.children.push(next)
      }
      if (last && entry.kind !== 'dir') next.entry = entry
      if (last && entry.kind === 'dir') next.entry = entry
      at = next
    })
  }
  return root.children
}

const isFolder = (branch: Branch) => branch.children.length > 0 || branch.entry?.kind === 'dir'

function Row({ branch, depth }: { branch: Branch; depth: number }) {
  const [open, setOpen] = useState(true)
  const folder = isFolder(branch)

  return (
    <>
      <div
        className="flex items-center gap-1.5 rounded py-0.5 pr-2 hover:bg-raised/50"
        style={{ paddingLeft: `${depth * 1.125 + 0.25}rem` }}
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
          <Folder className="size-3.5 shrink-0 text-ink-3" aria-hidden />
        ) : (
          <File className="size-3.5 shrink-0 text-ink-3" aria-hidden />
        )}

        <span className={folder ? 'font-mono text-[0.8125rem] font-medium text-ink' : 'font-mono text-[0.8125rem] text-ink-2'}>
          {branch.name}
        </span>

        {branch.entry?.note && (
          <span className="min-w-0 truncate text-2xs text-ink-3">{branch.entry.note}</span>
        )}
      </div>

      {open && branch.children.map((child) => <Row key={child.path} branch={child} depth={depth + 1} />)}
    </>
  )
}

/** Where the change lands, as a shape rather than a list. */
export function FileTreeBlock({ payload }: { payload: FileTreePayload }) {
  const entries = payload.entries ?? []
  const files = entries.filter((entry) => entry.kind !== 'dir').length

  return (
    <section className="my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      <header className="flex items-center justify-between border-b border-line px-3 py-2">
        <span className="text-2xs text-ink-3">
          {files} {files === 1 ? 'file' : 'files'}
        </span>
        {payload.root && <span className="font-mono text-2xs text-ink-3">{payload.root}/</span>}
      </header>

      <div className="py-1.5">
        {toTree(entries).map((branch) => (
          <Row key={branch.path} branch={branch} depth={0} />
        ))}
      </div>
    </section>
  )
}
