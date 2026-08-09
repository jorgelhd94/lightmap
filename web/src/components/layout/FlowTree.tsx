import { ChevronRight, GitBranch, Waypoints } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'

import { useFlows, useProcesses } from '@/api/queries'
import type { FlowSummary, ProcessSummary } from '@/api/types'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { useStoredState } from '@/hooks/useStoredState'

const anyValue = (value: string): value is string => typeof value === 'string'

/**
 * Everything traced for this project, always on screen, as a tree of folders. A lifecycle is the
 * folder and its paths are what is inside it, so a flow is never encountered without the thing it
 * is part of — which on its own is exactly how it reads, and is what made four separate flows
 * feel like four unrelated pages.
 */
export function FlowTree() {
  const project = useCurrentProject()
  const { data: processes } = useProcesses(project)
  const { data: flows } = useFlows(project)
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const { isMobile, setOpenMobile } = useSidebar()

  // Which folders are open is a preference, so it survives a reload the way an editor's does.
  const [openIDs, setOpenIDs] = useStoredState('lightmap.flowTree', '', anyValue)
  const open = new Set(openIDs.split(',').filter(Boolean))

  const go = (href: string) => {
    navigate(href)
    if (isMobile) setOpenMobile(false)
  }

  const toggle = (id: string) => {
    const next = new Set(open)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setOpenIDs([...next].join(','))
  }

  const loose = (flows ?? []).filter((f) => !f.processId)
  const inside = (id: string) => (flows ?? []).filter((f) => f.processId === id)

  // Navigating into a lifecycle opens its folder — once. Watching the preference instead meant
  // closing the folder re-opened it on the very next render, so it could never be closed at all.
  // The ref is what makes it happen on arrival rather than on every change.
  const holding = processes?.find((p) => holds(p.id, inside(p.id), pathname))?.id
  const seeded = useRef<string | undefined>(undefined)
  const stored = useRef(openIDs)
  stored.current = openIDs

  useEffect(() => {
    if (!holding || seeded.current === holding) return
    seeded.current = holding
    const already = stored.current.split(',').filter(Boolean)
    if (!already.includes(holding)) setOpenIDs([...already, holding].join(','))
  }, [holding, setOpenIDs])

  if ((processes?.length ?? 0) === 0 && loose.length === 0) {
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton
            tooltip="Flows"
            isActive={pathname.startsWith('/flows')}
            onClick={() => go('/flows')}
          >
            <Waypoints />
            <span>Flows</span>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }

  return (
    <SidebarMenu>
      {processes?.map((process) => (
        <Folder
          key={process.id}
          process={process}
          flows={inside(process.id)}
          pathname={pathname}
          open={open.has(process.id)}
          onToggle={() => toggle(process.id)}
          onPick={go}
        />
      ))}

      {loose.map((flow) => (
        <SidebarMenuItem key={flow.id}>
          <SidebarMenuButton
            tooltip={flow.name}
            isActive={pathname === `/flows/${flow.id}`}
            onClick={() => go(`/flows/${flow.id}`)}
          >
            <Waypoints className="text-flow" />
            <span className="truncate">{flow.name}</span>
          </SidebarMenuButton>
        </SidebarMenuItem>
      ))}
    </SidebarMenu>
  )
}

function holds(processId: string, flows: FlowSummary[], pathname: string): boolean {
  if (pathname === `/processes/${processId}`) return true
  return flows.some((f) => pathname === `/flows/${f.id}`)
}

interface FolderProps {
  process: ProcessSummary
  flows: FlowSummary[]
  pathname: string
  open: boolean
  onToggle: () => void
  onPick: (href: string) => void
}

function Folder({ process, flows, pathname, open, onToggle, onPick }: FolderProps) {
  return (
    <Collapsible asChild open={open} onOpenChange={onToggle} className="group/folder">
      <SidebarMenuItem>
        <CollapsibleTrigger asChild>
          <SidebarMenuButton tooltip={process.name}>
            <ChevronRight className="transition-transform group-data-[state=open]/folder:rotate-90" />
            <span className="truncate">{process.name}</span>
          </SidebarMenuButton>
        </CollapsibleTrigger>

        <CollapsibleContent>
          <SidebarMenuSub>
            <SidebarMenuSubItem>
              <SidebarMenuSubButton asChild isActive={pathname === `/processes/${process.id}`}>
                <button type="button" onClick={() => onPick(`/processes/${process.id}`)}>
                  <GitBranch className="size-3.5 shrink-0 text-brand-hi" aria-hidden />
                  <span className="min-w-0 flex-1 truncate">Lifecycle</span>
                  <span className="shrink-0 text-2xs text-ink-3">{process.stateCount}</span>
                </button>
              </SidebarMenuSubButton>
            </SidebarMenuSubItem>

            {flows.map((flow) => (
              <SidebarMenuSubItem key={flow.id}>
                <SidebarMenuSubButton asChild isActive={pathname === `/flows/${flow.id}`}>
                  <button type="button" onClick={() => onPick(`/flows/${flow.id}`)}>
                    <Waypoints className="size-3.5 shrink-0 text-flow" aria-hidden />
                    <span className="min-w-0 flex-1 truncate">{flow.name}</span>
                    <span className="shrink-0 text-2xs text-ink-3">{flow.nodeCount}</span>
                  </button>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
            ))}
          </SidebarMenuSub>
        </CollapsibleContent>
      </SidebarMenuItem>
    </Collapsible>
  )
}
