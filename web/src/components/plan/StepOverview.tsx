import { useMemo } from 'react'

import type { PlanStep } from '@/api/types'
import { NODE_HEIGHT, NODE_WIDTH, edgePath, layoutStepGraph } from '@/lib/stepGraph'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

interface StepOverviewProps {
  steps: PlanStep[]
  activeStepId: string | null
  onJumpToStep: (stepId: string) => void
}

// The order of work as a graph, not as a list: which steps block which. Clicking
// a node jumps to that step's section rather than opening a separate surface.
export function StepOverview({ steps, activeStepId, onJumpToStep }: StepOverviewProps) {
  const layout = useMemo(() => layoutStepGraph(steps), [steps])

  if (steps.length === 0) return null

  return (
    <div className="overflow-x-auto rounded-xl border border-line bg-sunken p-4">
      <div
        className="relative"
        style={{ width: layout.width, height: layout.height, minWidth: layout.width }}
      >
        <svg
          className="pointer-events-none absolute inset-0"
          width={layout.width}
          height={layout.height}
          aria-hidden
        >
          <defs>
            <marker
              id="step-arrow"
              viewBox="0 0 10 10"
              refX="9"
              refY="5"
              markerWidth="5"
              markerHeight="5"
              orient="auto-start-reverse"
            >
              <path d="M 0 0 L 10 5 L 0 10 z" className="fill-line-strong" />
            </marker>
          </defs>
          {layout.edges.map((edge) => {
            const touchesActive = edge.from === activeStepId || edge.to === activeStepId
            return (
              <path
                key={edge.id}
                d={edgePath(edge.points)}
                fill="none"
                strokeWidth={touchesActive ? 1.8 : 1.2}
                className={touchesActive ? 'stroke-brand' : 'stroke-line-strong'}
                markerEnd="url(#step-arrow)"
              />
            )
          })}
        </svg>

        {layout.nodes.map(({ step, x, y }, index) => (
          <button
            key={step.id}
            type="button"
            onClick={() => onJumpToStep(step.id)}
            style={{ left: x, top: y, width: NODE_WIDTH, height: NODE_HEIGHT }}
            title={step.title}
            className={cn(
              'absolute flex overflow-hidden rounded-lg border bg-surface text-left transition-colors',
              'focus:outline-none focus-visible:ring-2 focus-visible:ring-ring',
              step.id === activeStepId
                ? 'border-brand shadow-e2'
                : 'border-line hover:border-line-strong hover:bg-raised',
            )}
          >
            <span className={cn('w-1 shrink-0', RISK_META[step.risk].bar)} aria-hidden />
            <span className="flex min-w-0 flex-col justify-center gap-0.5 px-2.5 py-1">
              <span className="tabular font-mono text-2xs text-ink-3">
                {index + 1} · {step.id}
              </span>
              <span className="line-clamp-2 text-xs font-medium leading-tight text-ink">
                {step.title}
              </span>
            </span>
          </button>
        ))}
      </div>
    </div>
  )
}
