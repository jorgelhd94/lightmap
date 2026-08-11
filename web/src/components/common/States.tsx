import { LoaderCircle, TriangleAlert, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

export function Spinner({ label = 'Loading…', className }: { label?: string; className?: string }) {
  return (
    <div
      className={cn('flex items-center justify-center gap-2.5 py-20 text-sm text-ink-3', className)}
      role="status"
    >
      <LoaderCircle className="size-4 animate-spin text-brand" aria-hidden />
      {label}
    </div>
  )
}

export function ErrorState({ error, children }: { error: unknown; children?: ReactNode }) {
  const message = error instanceof Error ? error.message : 'Something went wrong'
  return (
    <div
      role="alert"
      className="flex items-start gap-3 rounded-lg border border-danger/30 bg-danger-soft px-4 py-3 text-sm"
    >
      <TriangleAlert className="mt-0.5 size-4 shrink-0 text-danger" aria-hidden />
      <div className="min-w-0 space-y-1">
        <p className="font-medium text-danger">{message}</p>
        {children}
      </div>
    </div>
  )
}

interface EmptyStateProps {
  icon?: LucideIcon
  title: string
  hint?: string
  action?: ReactNode
}

export function EmptyState({ icon: Icon, title, hint, action }: EmptyStateProps) {
  return (
    <div className="relative overflow-hidden rounded-xl border border-dashed border-line bg-surface/60 px-6 py-16 text-center">
      <div className="grid-fade pointer-events-none absolute inset-0 opacity-40" aria-hidden />
      <div className="relative flex flex-col items-center gap-3">
        {Icon && (
          <span className="grid size-10 place-items-center rounded-full border border-line bg-raised">
            <Icon className="size-4.5 text-ink-3" aria-hidden />
          </span>
        )}
        <div className="space-y-1">
          <p className="text-sm font-medium text-ink">{title}</p>
          {hint && <p className="mx-auto max-w-sm text-sm text-ink-3">{hint}</p>}
        </div>
        {action}
      </div>
    </div>
  )
}
