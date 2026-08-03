import { File, Folder } from 'lucide-react'

import type { FileTreeEntry, FileTreePayload } from '@/api/types'

function depthOf(entry: FileTreeEntry): number {
  return entry.path.split('/').length - 1
}

function nameOf(entry: FileTreeEntry): string {
  const segments = entry.path.split('/')
  return segments[segments.length - 1] ?? entry.path
}

export function FileTreeBlock({ payload }: { payload: FileTreePayload }) {
  return (
    <ul className="space-y-0.5">
      {payload.entries.map((entry) => (
        <li
          key={entry.path}
          className="flex items-center gap-2 rounded px-1 py-0.5 text-xs hover:bg-raised/50"
          style={{ paddingLeft: `${depthOf(entry) * 14 + 4}px` }}
        >
          {entry.kind === 'dir' ? (
            <Folder className="size-3.5 shrink-0 text-contract" aria-hidden />
          ) : (
            <File className="size-3.5 shrink-0 text-ink-3" aria-hidden />
          )}
          <span className={entry.kind === 'dir' ? 'font-mono text-contract' : 'font-mono text-ink'}>
            {nameOf(entry)}
            {entry.kind === 'dir' && '/'}
          </span>
          {entry.note && <span className="truncate text-2xs text-ink-3">{entry.note}</span>}
        </li>
      ))}
    </ul>
  )
}
