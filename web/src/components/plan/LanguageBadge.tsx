import { Languages } from 'lucide-react'

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { languageOverride } from '@/lib/language'

/** Resolves a BCP 47 tag to its own endonym, falling back to the raw tag. */
function displayName(tag: string): string {
  try {
    const names = new Intl.DisplayNames([tag], { type: 'language' })
    return names.of(tag) ?? tag
  } catch {
    return tag
  }
}

// Only shown when the plan is not in English: the chrome around it is, so the
// badge exists to say "the prose below is not".
export function LanguageBadge({ language }: { language: string }) {
  const tag = languageOverride(language)
  if (!tag) return null

  const name = displayName(tag)

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="inline-flex items-center gap-1 rounded-md border border-line bg-raised px-1.5 py-0.5 text-2xs text-ink-3">
          <Languages className="size-3" aria-hidden />
          <span className="uppercase">{tag}</span>
        </span>
      </TooltipTrigger>
      <TooltipContent>
        <span className="capitalize">{name}</span> — the agent wrote this plan in the language
        you asked for.
      </TooltipContent>
    </Tooltip>
  )
}
