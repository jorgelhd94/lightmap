import { Sparkle } from 'lucide-react'

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

export function ChangedBadge() {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="inline-flex items-center gap-1 rounded border border-brand/30 bg-brand-soft px-1.5 py-0.5 text-2xs font-medium text-brand-hi">
          <Sparkle className="size-2.5" aria-hidden />
          Changed
        </span>
      </TooltipTrigger>
      <TooltipContent>The agent rewrote this after your last review</TooltipContent>
    </Tooltip>
  )
}
