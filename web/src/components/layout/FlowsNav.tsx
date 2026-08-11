import { Waypoints } from 'lucide-react'
import { useLocation, useNavigate } from 'react-router-dom'

import { useFlows, useProcesses } from '@/api/queries'
import { FlowTree } from '@/components/layout/FlowTree'
import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useCurrentProject } from '@/hooks/useCurrentProject'

/** Everything traced for this project: the index first, then the tree it indexes. */
export function FlowsNav() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const { isMobile, setOpenMobile } = useSidebar()
  const project = useCurrentProject()
  // The same two queries the tree runs; react-query hands back its cache rather than asking twice.
  const { data: flows } = useFlows(project)
  const { data: processes } = useProcesses(project)
  const traced = (flows?.length ?? 0) > 0 || (processes?.length ?? 0) > 0

  const go = (href: string) => {
    navigate(href)
    if (isMobile) setOpenMobile(false)
  }

  return (
    <>
      <SidebarGroup>
        <SidebarGroupLabel>General</SidebarGroupLabel>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton isActive={pathname === '/flows'} onClick={() => go('/flows')}>
              <Waypoints />
              <span>All flows</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>

      {/* A lifecycle is a folder and its paths are inside it, so a flow is never met on its own. */}
      {traced && (
        <SidebarGroup>
          <SidebarGroupLabel>Traced</SidebarGroupLabel>
          <FlowTree />
        </SidebarGroup>
      )}
    </>
  )
}
