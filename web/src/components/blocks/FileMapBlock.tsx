import { FilePlus2, FilePen, FileX2, type LucideIcon } from 'lucide-react'

import type { FileMapPayload } from '@/api/types'

const GROUPS = [
  { key: 'create', label: 'Create', icon: FilePlus2, tone: 'text-success' },
  { key: 'modify', label: 'Modify', icon: FilePen, tone: 'text-question' },
  { key: 'delete', label: 'Delete', icon: FileX2, tone: 'text-danger' },
] as const satisfies readonly { key: keyof FileMapPayload; label: string; icon: LucideIcon; tone: string }[]

export function FileMapBlock({ payload }: { payload: FileMapPayload }) {
  return (
    <div className="space-y-3">
      {GROUPS.map(({ key, label, icon: Icon, tone }) => {
        const files = payload[key]
        if (!files || files.length === 0) return null

        return (
          <div key={key}>
            <p className={`flex items-center gap-1.5 text-2xs font-medium uppercase tracking-wider ${tone}`}>
              <Icon className="size-3" aria-hidden />
              {label}
              <span className="tabular text-ink-3">{files.length}</span>
            </p>
            <ul className="mt-1 space-y-0.5">
              {files.map((file) => (
                <li key={file} className="break-all pl-4.5 font-mono text-xs text-ink-2">
                  {file}
                </li>
              ))}
            </ul>
          </div>
        )
      })}
    </div>
  )
}
