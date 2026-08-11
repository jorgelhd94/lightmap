import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'

interface StalePlanBannerProps {
  /** True while the fresh copy is on its way, so the button is not pressed twice. */
  reloading: boolean
  onReload: () => void
}

/**
 * The document on screen is older than the plan on the server — the agent wrote while it was
 * open. The old version is still perfectly readable, which is why this is a banner and never a
 * dialog; sticky, so the answer to "do I need to reload?" is visible from anywhere in the plan.
 */
export function StalePlanBanner({ reloading, onReload }: StalePlanBannerProps) {
  return (
    <section
      role="status"
      className="sticky top-4 z-30 mb-4 flex items-center gap-3 rounded-lg border border-flow/40 bg-flow-soft px-4 py-2 shadow-e1"
    >
      <RefreshCw className={`size-4 shrink-0 text-flow ${reloading ? 'animate-spin' : ''}`} aria-hidden />
      <p className="flex-1 text-xs font-medium text-ink">
        The agent updated this plan — the document below is an older version.
      </p>
      <Button
        size="xs"
        variant="ghost"
        disabled={reloading}
        onClick={onReload}
        className="border border-flow/40 bg-canvas/40 text-flow hover:bg-canvas/70 hover:text-flow"
      >
        Reload plan
      </Button>
    </section>
  )
}
