import { Languages } from 'lucide-react'

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

/**
 * The chrome around a plan is English whatever the plan is written in. This marks that the prose
 * below it is not, so nobody reads the mix as a bug.
 */
export function LanguageBadge({ language }: { language: string }) {
  const tag = language.trim()
  if (!tag || tag.toLowerCase().startsWith('en')) return null

  const name = new Intl.DisplayNames(['en'], { type: 'language' }).of(tag) ?? tag

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="inline-flex shrink-0 items-center gap-1 rounded-md border border-line bg-sunken px-1.5 py-0.5 text-2xs font-medium uppercase text-ink-3">
          <Languages className="size-3" aria-hidden />
          {tag}
        </span>
      </TooltipTrigger>
      <TooltipContent>This plan is written in {name}</TooltipContent>
    </Tooltip>
  )
}
