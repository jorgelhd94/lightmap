import { ArrowRight, Unplug, Waypoints, X } from 'lucide-react'
import { Link } from 'react-router-dom'

import type { ProcessState, ProcessTransition } from '@/api/types'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface TransitionPanelProps {
  state: string
  transitions: ProcessTransition[]
  states: ProcessState[]
  onClose: () => void
}

/**
 * What can move the thing out of the state you picked. Each row links to the flow that carries it
 * out, which is the join between the two layers — the lifecycle says when, the flow says what.
 */
export function TransitionPanel({ state, transitions, states, onClose }: TransitionPanelProps) {
  const nameOf = (key: string) => states.find((s) => s.key === key)?.name ?? key

  return (
    <aside className="absolute inset-y-0 right-0 z-10 w-80 overflow-y-auto border-l border-line bg-surface p-4 shadow-e3">
      <header className="flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <p className="text-2xs font-medium uppercase tracking-wider text-ink-3">Leaving</p>
          <h2 className="mt-0.5 text-sm font-semibold text-ink">{state}</h2>
        </div>
        <Button variant="ghost" size="icon" onClick={onClose} aria-label="Close" className="size-6">
          <X className="size-4" />
        </Button>
      </header>

      <ul className="mt-4 space-y-3">
        {transitions.map((t, i) => (
          <li
            key={i}
            className={cn(
              'rounded-lg border p-3',
              t.unwired ? 'border-danger/40 bg-danger-soft' : 'border-line bg-sunken',
            )}
          >
            <p className="flex items-center gap-1.5 text-2xs text-ink-3">
              <ArrowRight className="size-3.5" aria-hidden />
              {nameOf(t.to)}
              {t.unwired && (
                <span className="ml-auto inline-flex items-center gap-1 text-danger">
                  <Unplug className="size-3" aria-hidden />
                  nobody emits it
                </span>
              )}
            </p>
            <p className="mt-1 break-all font-mono text-xs text-ink">{t.trigger}</p>
            {t.detail && <p className="mt-1 text-2xs leading-relaxed text-ink-2">{t.detail}</p>}

            <p className="mt-2 break-all font-mono text-2xs text-ink-3">
              {t.file}:{t.line}
            </p>

            {t.flowId ? (
              <Link
                to={`/flows/${t.flowId}`}
                className="mt-2 inline-flex items-center gap-1.5 text-2xs text-brand-hi hover:underline"
              >
                <Waypoints className="size-3.5" aria-hidden />
                What it does
              </Link>
            ) : (
              t.flow && <p className="mt-2 text-2xs text-ink-3">Flow not traced yet: {t.flow}</p>
            )}
          </li>
        ))}
      </ul>
    </aside>
  )
}
