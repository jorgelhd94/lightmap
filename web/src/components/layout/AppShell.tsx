import { PanelLeft } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'

import { BrandMark } from '@/components/layout/BrandMark'
import { CommandPalette } from '@/components/layout/CommandPalette'
import { SidebarNav } from '@/components/layout/SidebarNav'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'

// The shell owns navigation and the search entry point. Each page owns its own
// scroll container, because the plan document and the plan list want different
// gutters and different sticky behaviour.
export function AppShell({ children }: { children: ReactNode }) {
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey)) {
        event.preventDefault()
        setPaletteOpen((open) => !open)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  return (
    <div className="flex h-full bg-canvas">
      <aside className="hidden w-60 shrink-0 border-r border-line bg-surface lg:block">
        <SidebarNav onOpenSearch={() => setPaletteOpen(true)} />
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

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-12 shrink-0 items-center gap-2 border-b border-line bg-canvas/80 px-3 backdrop-blur lg:hidden">
          <Button variant="ghost" size="icon" onClick={() => setMobileOpen(true)}>
            <PanelLeft className="size-4" />
            <span className="sr-only">Open navigation</span>
          </Button>
          <BrandMark />
        </header>

        <main className="min-h-0 flex-1">{children}</main>
      </div>

      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} />
    </div>
  )
}
