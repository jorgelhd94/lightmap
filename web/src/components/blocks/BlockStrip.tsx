import type { ReactNode } from 'react'

/**
 * What survives of the old block header: a filename and a copy button, and only when there is
 * something to say. The block type is never named — the slash menu is where types have names.
 */
export function BlockStrip({ label, actions }: { label?: ReactNode; actions?: ReactNode }) {
  if (!label && !actions) return null

  return (
    <div className="flex items-center gap-2 px-3 pb-1.5 text-2xs text-ink-3">
      {label && <span className="min-w-0 flex-1 truncate font-mono">{label}</span>}
      {!label && <span className="flex-1" aria-hidden />}
      <span className="flex shrink-0 items-center gap-0.5 opacity-0 transition group-hover/node:opacity-100 focus-within:opacity-100">
        {actions}
      </span>
    </div>
  )
}
