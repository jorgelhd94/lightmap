import { Maximize2, Minus, Plus, RotateCcw } from 'lucide-react'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'

const STEPS = [0.75, 1, 1.5, 2, 3, 4]

interface DiagramViewProps {
  svg: string
  caption?: string
}

/**
 * A diagram is drawn to fit the reading column, which is narrow for anything with more than a few
 * nodes. Opening it fills the viewport and lets it be scaled past that — the SVG is vector, so
 * there is nothing to lose by magnifying it.
 */
export function DiagramView({ svg, caption }: DiagramViewProps) {
  const [open, setOpen] = useState(false)
  const [step, setStep] = useState(1)

  const scale = STEPS[step] ?? 1
  const zoom = (by: number) => setStep((was) => Math.min(STEPS.length - 1, Math.max(0, was + by)))

  return (
    <>
      <Button
        variant="ghost"
        size="icon"
        aria-label="Open the diagram larger"
        onClick={() => {
          setStep(1)
          setOpen(true)
        }}
        className="absolute right-2 top-2 size-7 bg-surface/80 text-ink-3 opacity-0 backdrop-blur transition-opacity hover:text-ink group-hover/diagram:opacity-100 focus-visible:opacity-100"
      >
        <Maximize2 className="size-3.5" />
      </Button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent
          showCloseButton
          className="flex h-[92vh] max-w-[95vw] flex-col gap-0 border-line bg-canvas p-0 sm:max-w-[95vw]"
        >
          <DialogHeader className="flex-row items-center gap-3 border-b border-line px-4 py-2.5">
            <DialogTitle className="min-w-0 flex-1 truncate text-left text-xs font-medium text-ink-2">
              {caption || 'Diagram'}
            </DialogTitle>
            <DialogDescription className="sr-only">
              The plan's diagram, scaled to fill the window.
            </DialogDescription>

            <div className="flex shrink-0 items-center gap-1 pr-8">
              <Button
                variant="ghost"
                size="icon"
                aria-label="Zoom out"
                disabled={step === 0}
                onClick={() => zoom(-1)}
                className="size-7 text-ink-3 hover:text-ink"
              >
                <Minus className="size-3.5" />
              </Button>
              <span className="w-12 text-center font-mono text-2xs tabular-nums text-ink-3">
                {Math.round(scale * 100)}%
              </span>
              <Button
                variant="ghost"
                size="icon"
                aria-label="Zoom in"
                disabled={step === STEPS.length - 1}
                onClick={() => zoom(1)}
                className="size-7 text-ink-3 hover:text-ink"
              >
                <Plus className="size-3.5" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                aria-label="Reset the zoom"
                onClick={() => setStep(1)}
                className="size-7 text-ink-3 hover:text-ink"
              >
                <RotateCcw className="size-3.5" />
              </Button>
            </div>
          </DialogHeader>

          {/* Scrolls in both directions once magnified, so a wide diagram can be walked across. */}
          <div className="lm-diagram min-h-0 flex-1 overflow-auto p-6">
            <div
              className={cn('flex min-h-full items-center justify-center', scale > 1 && 'justify-start')}
              style={{ width: `${scale * 100}%` }}
              dangerouslySetInnerHTML={{ __html: svg }}
            />
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}
