import { useEffect, useState, type ReactNode } from 'react'

import { CommandPalette } from '@/components/layout/CommandPalette'
import { FeaturePanel } from '@/components/layout/FeaturePanel'
import { FeatureRail } from '@/components/layout/FeatureRail'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'

/**
 * Two columns of navigation and the page. The rail picks the app, the panel is that app's own
 * menu, and what they have in common — the identity and the project — sits above both.
 *
 * The primitive is still shadcn's, for the tooltip and menu parts the panel is built from, but
 * nothing collapses any more: the rail is already the narrow state a collapse would produce.
 */
export function AppShell({ children }: { children: ReactNode }) {
  const [paletteOpen, setPaletteOpen] = useState(false)

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setPaletteOpen((open) => !open)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  return (
    <SidebarProvider open>
      <FeatureRail />
      <FeaturePanel onOpenSearch={() => setPaletteOpen(true)} />

      <SidebarInset className="min-w-0 bg-canvas">{children}</SidebarInset>

      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} />
    </SidebarProvider>
  )
}
