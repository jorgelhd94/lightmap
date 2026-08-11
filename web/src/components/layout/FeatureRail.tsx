import { Link, useLocation } from 'react-router-dom'

import { BrandMark } from '@/components/layout/BrandMark'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { FEATURES, featureAt } from '@/lib/feature'
import { cn } from '@/lib/utils'

/**
 * The apps, not the pages. A tile here swaps the whole panel beside it, which is why it carries no
 * label: the panel names where you are, and two entries do not need naming twice.
 */
export function FeatureRail() {
  const { pathname } = useLocation()
  const here = featureAt(pathname)

  return (
    <nav
      aria-label="Features"
      className="flex w-16 shrink-0 flex-col items-center gap-2 border-r border-line bg-canvas py-3"
    >
      <BrandMark />
      <span aria-hidden className="my-1 h-px w-7 bg-line" />

      {FEATURES.map((feature) => {
        const on = here === feature.key
        return (
          <Tooltip key={feature.key}>
            <TooltipTrigger asChild>
              <Link
                to={feature.href}
                aria-current={on ? 'page' : undefined}
                className={cn(
                  'grid size-10 place-items-center rounded-xl outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring',
                  on ? feature.lit : 'bg-raised text-ink-3 hover:text-ink',
                )}
              >
                <feature.icon className="size-[1.15rem]" />
                <span className="sr-only">{feature.label}</span>
              </Link>
            </TooltipTrigger>
            <TooltipContent side="right" className="flex flex-col gap-0.5">
              <span className="font-medium">{feature.label}</span>
              <span className="text-2xs opacity-70">{feature.hint}</span>
            </TooltipContent>
          </Tooltip>
        )
      })}
    </nav>
  )
}
