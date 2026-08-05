import { NodeViewWrapper, type NodeViewProps } from '@tiptap/react'
import { FilePlus2, FilePen, FileX2, type LucideIcon } from 'lucide-react'

import { PathRows } from '@/editor/nodeviews/PathRows'
import { cn } from '@/lib/utils'

interface Group {
  key: 'create' | 'modify' | 'delete'
  label: string
  icon: LucideIcon
  text: string
}

/** The verb is the whole point of this block, so it carries the colour rather than the path. */
const GROUPS: Group[] = [
  { key: 'create', label: 'Create', icon: FilePlus2, text: 'text-success' },
  { key: 'modify', label: 'Modify', icon: FilePen, text: 'text-question' },
  { key: 'delete', label: 'Delete', icon: FileX2, text: 'text-danger' },
]

const list = (value: unknown): string[] => (Array.isArray(value) ? value.map(String) : [])

/** Where the change lands, grouped by what happens to each file. */
export function FileMapView({ node, updateAttributes }: NodeViewProps) {
  return (
    <NodeViewWrapper
      as="section"
      data-file-map=""
      contentEditable={false}
      className="my-3.5 rounded-lg border border-line bg-sunken px-4 py-3"
    >
      <div className="flex flex-col gap-3">
        {GROUPS.map((group) => (
          <div key={group.key} className="flex gap-2.5">
            <div
              className={cn('flex w-20 shrink-0 items-center gap-1.5 pt-0.5 text-2xs uppercase tracking-wider', group.text)}
            >
              <group.icon className="size-3.5" aria-hidden />
              {group.label}
            </div>
            <PathRows
              className="min-w-0 flex-1"
              values={list(node.attrs[group.key])}
              onChange={(values) => updateAttributes({ [group.key]: values })}
              placeholder={`No files to ${group.label.toLowerCase()}`}
              label={`${group.label} path`}
            />
          </div>
        ))}
      </div>
    </NodeViewWrapper>
  )
}
