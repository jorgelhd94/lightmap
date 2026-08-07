import { useEffect, useState, type ReactNode } from 'react'

import { CommandPalette } from '@/components/layout/CommandPalette'
import { SidebarNav } from '@/components/layout/SidebarNav'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import { useStoredState } from '@/hooks/useStoredState'

type SidebarState = 'open' | 'closed'

function isSidebarState(value: string): value is SidebarState {
  return value === 'open' || value === 'closed'
}

export function AppShell({ children }: { children: ReactNode }) {
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [sidebar, setSidebar] = useStoredState<SidebarState>('lightmap.sidebar', 'open', isSidebarState)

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
    // ⌘B, the rail, the icon-collapse and the mobile sheet all come from the primitive; the state
    // is still ours to persist, which is why open is controlled rather than left to its cookie.
    <SidebarProvider
      open={sidebar === 'open'}
      onOpenChange={(open) => setSidebar(open ? 'open' : 'closed')}
    >
      <SidebarNav onOpenSearch={() => setPaletteOpen(true)} />

      <SidebarInset className="min-w-0 bg-canvas">{children}</SidebarInset>

      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} />
    </SidebarProvider>
  )
}
