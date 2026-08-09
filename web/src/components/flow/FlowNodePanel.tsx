import { X } from 'lucide-react'

import type { FlowNode } from '@/api/types'
import { Button } from '@/components/ui/button'
import { KIND_META } from '@/lib/flowKind'
import { cn } from '@/lib/utils'

/** The citation, large enough to copy. Picking a node is asking where in the code this happens. */
export function FlowNodePanel({ node, onClose }: { node: FlowNode; onClose: () => void }) {
  const meta = KIND_META[node.kind]
  const Icon = meta.icon

  return (
    <aside className="absolute inset-y-0 right-0 z-10 w-80 border-l border-line bg-surface p-4 shadow-e3">
      <header className="flex items-start gap-2">
        <Icon className={cn('mt-0.5 size-4 shrink-0', meta.accent)} aria-hidden />
        <div className="min-w-0 flex-1">
          <p className={cn('text-2xs font-medium uppercase tracking-wider', meta.accent)}>
            {meta.label}
          </p>
          <h2 className="mt-0.5 text-sm font-semibold text-ink">{node.label}</h2>
        </div>
        <Button variant="ghost" size="icon" onClick={onClose} aria-label="Close" className="size-6">
          <X className="size-4" />
        </Button>
      </header>

      {node.detail && <p className="mt-3 text-doc text-ink-2">{node.detail}</p>}

      <dl className="mt-4 space-y-2 border-t border-line pt-4 text-2xs">
        <Row term="File">
          <span className="break-all font-mono text-ink-2">
            {node.file}:{node.line}
          </span>
        </Row>
        {node.symbol && (
          <Row term="Symbol">
            <span className="break-all font-mono text-ink-2">{node.symbol}</span>
          </Row>
        )}
        {node.service && <Row term="Service">{node.service}</Row>}
      </dl>
    </aside>
  )
}

function Row({ term, children }: { term: string; children: React.ReactNode }) {
  return (
    <div className="grid grid-cols-[4.5rem_1fr] gap-2">
      <dt className="text-ink-3">{term}</dt>
      <dd className="min-w-0 text-ink-2">{children}</dd>
    </div>
  )
}
