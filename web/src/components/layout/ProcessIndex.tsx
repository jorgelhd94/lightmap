import { GitBranch, Waypoints } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useCurrentProcess } from '@/hooks/useCurrentProcess'

/**
 * The lifecycle you are reading and every path inside it, in the order the thing lives them. It is
 * a table of contents rather than navigation: the point is that a flow never looks like the whole
 * story, because on its own that is exactly how it reads.
 */
export function ProcessIndex() {
  const index = useCurrentProcess()
  const navigate = useNavigate()
  const { isMobile, setOpenMobile } = useSidebar()

  if (!index) return null
  const { flows, active } = index

  const go = (href: string) => {
    navigate(href)
    if (isMobile) setOpenMobile(false)
  }

  return (
    <SidebarGroup>
      <SidebarGroupLabel>{index.name}</SidebarGroupLabel>
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton
            tooltip="The states and what moves between them"
            isActive={active === 'lifecycle'}
            onClick={() => go(`/processes/${index.id}`)}
          >
            <GitBranch />
            <span>Lifecycle</span>
          </SidebarMenuButton>

          {flows.length > 0 && (
            <SidebarMenuSub>
              {flows.map((flow) => (
                <SidebarMenuSubItem key={flow.id}>
                  <SidebarMenuSubButton asChild isActive={active === flow.id}>
                    <button type="button" onClick={() => go(`/flows/${flow.id}`)}>
                      <Waypoints className="size-3.5 shrink-0 text-flow" aria-hidden />
                      <span className="min-w-0 flex-1 truncate">{flow.name}</span>
                      <span className="shrink-0 text-2xs text-ink-3">{flow.nodeCount}</span>
                    </button>
                  </SidebarMenuSubButton>
                </SidebarMenuSubItem>
              ))}
            </SidebarMenuSub>
          )}
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarGroup>
  )
}
