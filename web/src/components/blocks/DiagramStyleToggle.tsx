import { PenTool, Spline, type LucideIcon } from 'lucide-react'

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useStoredState } from '@/hooks/useStoredState'
import { cn } from '@/lib/utils'

export type DiagramStyle = 'sketch' | 'clean'

function isDiagramStyle(value: string): value is DiagramStyle {
  return value === 'sketch' || value === 'clean'
}

const OPTIONS: { value: DiagramStyle; label: string; icon: LucideIcon }[] = [
  { value: 'sketch', label: 'Hand-drawn', icon: PenTool },
  { value: 'clean', label: 'Crisp', icon: Spline },
]

/** Shared across every diagram on the page, and remembered between visits. */
export function useDiagramStyle() {
  return useStoredState<DiagramStyle>('lightmap.diagramStyle', 'sketch', isDiagramStyle)
}

export function DiagramStyleToggle() {
  const [style, setStyle] = useDiagramStyle()

  return (
    <div role="group" aria-label="Diagram style" className="flex items-center">
      {OPTIONS.map(({ value, label, icon: Icon }) => (
        <Tooltip key={value}>
          <TooltipTrigger asChild>
            <button
              type="button"
              onClick={() => setStyle(value)}
              aria-pressed={style === value}
              className={cn(
                'rounded p-1 transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                style === value
                  ? 'bg-raised text-ink'
                  : 'text-ink-3 opacity-0 hover:text-ink-2 focus-visible:opacity-100 group-hover/block:opacity-100',
              )}
            >
              <Icon className="size-3.5" />
              <span className="sr-only">{label}</span>
            </button>
          </TooltipTrigger>
          <TooltipContent>{label}</TooltipContent>
        </Tooltip>
      ))}
    </div>
  )
}
