import { PanelLeft } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'

import { BrandMark } from '@/components/layout/BrandMark'
import { CommandPalette } from '@/components/layout/CommandPalette'
import { SidebarNav } from '@/components/layout/SidebarNav'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useStoredState } from '@/hooks/useStoredState'
import { cn } from '@/lib/utils'

type SidebarState = 'open' | 'closed'

function isSidebarState(value: string): value is SidebarState {
  return value === 'open' || value === 'closed'
}

export function AppShell({ children }: { children: ReactNode }) {
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)
  const [sidebar, setSidebar] = useStoredState<SidebarState>(
    'lightmap.sidebar',
    'open',
    isSidebarState,
  )
  const collapsed = sidebar === 'closed'

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const key = event.key.toLowerCase()
      if (!event.metaKey && !event.ctrlKey) return
      if (key === 'k') {
        event.preventDefault()
        setPaletteOpen((open) => !open)
      }
      // The editor convention for the same thing, so muscle memory carries over.
      if (key === 'b') {
        event.preventDefault()
        setSidebar(collapsed ? 'open' : 'closed')
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [collapsed, setSidebar])

  return (
    <div className="flex h-full bg-canvas">
      <aside
        className={cn(
          'hidden shrink-0 border-r border-line bg-surface transition-[width] duration-200 lg:block',
          collapsed ? 'w-0 overflow-hidden border-r-0' : 'w-60',
        )}
      >
        <SidebarNav
          onOpenSearch={() => setPaletteOpen(true)}
          onCollapse={() => setSidebar('closed')}
        />
      </aside>

      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent side="left" className="w-64 border-line bg-surface p-0">
          <SheetTitle className="sr-only">Navigation</SheetTitle>
          <SheetDescription className="sr-only">Plans, statuses and sources</SheetDescription>
          <SidebarNav
            onOpenSearch={() => {
              setMobileOpen(false)
              setPaletteOpen(true)
            }}
            onNavigate={() => setMobileOpen(false)}
          />
        </SheetContent>
      </Sheet>

      <div className="relative flex min-w-0 flex-1 flex-col">
        <header className="flex h-12 shrink-0 items-center gap-2 border-b border-line bg-canvas/80 px-3 backdrop-blur lg:hidden">
          <Button variant="ghost" size="icon" onClick={() => setMobileOpen(true)}>
            <PanelLeft className="size-4" />
            <span className="sr-only">Open navigation</span>
          </Button>
          <BrandMark />
        </header>

        {collapsed && (
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                type="button"
                onClick={() => setSidebar('open')}
                className="absolute left-2 top-2.5 z-30 hidden rounded-md border border-line bg-surface/90 p-1.5 text-ink-3 shadow-e2 backdrop-blur transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:block"
              >
                <PanelLeft className="size-4" />
                <span className="sr-only">Show navigation</span>
              </button>
            </TooltipTrigger>
            <TooltipContent side="right">Show navigation · ⌘B</TooltipContent>
          </Tooltip>
        )}

        <main className="min-h-0 flex-1">{children}</main>
      </div>

      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} />
    </div>
  )
}
