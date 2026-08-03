import type { DiffPayload } from '@/api/types'
import { classifyDiffLine, type DiffLineKind } from '@/lib/diff'
import { cn } from '@/lib/utils'

const LINE_STYLES: Record<DiffLineKind, string> = {
  add: 'bg-success-soft/60 text-success before:content-["+"]',
  remove: 'bg-danger-soft/60 text-danger before:content-["-"]',
  meta: 'text-ink-3 before:content-[""]',
  context: 'text-ink-2 before:content-[""]',
}

export function DiffBlock({ payload }: { payload: DiffPayload }) {
  const lines = payload.patch.split('\n')

  return (
    <div className="-m-3 max-h-96 overflow-auto">
      <pre className="font-mono text-xs leading-[1.6]">
        {lines.map((line, index) => {
          const kind = classifyDiffLine(line)
          return (
            <div
              key={index}
              className={cn(
                'whitespace-pre-wrap break-all py-px pl-6 pr-3 before:absolute before:left-2 before:select-none before:opacity-50 relative',
                LINE_STYLES[kind],
              )}
            >
              {kind === 'add' || kind === 'remove' ? line.slice(1) : line || ' '}
            </div>
          )
        })}
      </pre>
    </div>
  )
}
