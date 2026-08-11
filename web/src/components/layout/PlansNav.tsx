import { Archive, ChevronRight, Inbox, Layers } from 'lucide-react'
import { useLocation, useNavigate } from 'react-router-dom'

import { usePlanCounts } from '@/api/queries'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { archivedHref, planListHref } from '@/hooks/usePlanFilters'
import { NEEDS_REVIEW, STATUS_META, STATUS_ORDER } from '@/lib/status'

/** The queue, the whole list and what has been put away — every one of them the same list, narrowed. */
export function PlansNav() {
  const project = useCurrentProject()
  // One request for the shape of the queue, rather than three lists downloaded to be counted.
  const { data: queue } = usePlanCounts(project)
  const { pathname, search } = useLocation()
  const navigate = useNavigate()
  const { isMobile, setOpenMobile } = useSidebar()

  const counts = queue?.byStatus ?? {}
  const archived = queue?.archived ?? 0
  const inbox = NEEDS_REVIEW.reduce((total, status) => total + (counts[status] ?? 0), 0)
  const here = `${pathname}${search}`

  const go = (href: string) => {
    navigate(href)
    if (isMobile) setOpenMobile(false)
  }

  // Open when you are already inside a status, so the tree reflects where you are.
  const inStatus = STATUS_ORDER.some((status) => here === planListHref([status], project))
  const hasStatuses = STATUS_ORDER.some((status) => (counts[status] ?? 0) > 0)

  return (
    <SidebarGroup>
      <SidebarGroupLabel>General</SidebarGroupLabel>
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton
            isActive={here === planListHref(NEEDS_REVIEW, project)}
            onClick={() => go(planListHref(NEEDS_REVIEW, project))}
          >
            <Inbox />
            <span>Review queue</span>
          </SidebarMenuButton>
          {inbox > 0 && <SidebarMenuBadge className="text-brand-hi">{inbox}</SidebarMenuBadge>}
        </SidebarMenuItem>

        {/* The statuses hang under All plans because they are the same list, narrowed. */}
        <Collapsible asChild defaultOpen={inStatus} className="group/collapsible">
          <SidebarMenuItem>
            <SidebarMenuButton
              isActive={here === planListHref([], project)}
              onClick={() => go(planListHref([], project))}
            >
              <Layers />
              <span>All plans</span>
            </SidebarMenuButton>

            {hasStatuses && (
              <>
                <CollapsibleTrigger asChild>
                  <button
                    type="button"
                    aria-label="Show the statuses"
                    className="absolute right-1 top-1 flex size-6 items-center justify-center rounded-md text-ink-3 transition-transform hover:bg-sidebar-accent hover:text-ink group-data-[state=open]/collapsible:rotate-90"
                  >
                    <ChevronRight className="size-3.5" />
                  </button>
                </CollapsibleTrigger>
                <CollapsibleContent>
                  <SidebarMenuSub>
                    {STATUS_ORDER.filter((status) => (counts[status] ?? 0) > 0).map((status) => {
                      const href = planListHref([status], project)
                      return (
                        <SidebarMenuSubItem key={status}>
                          <SidebarMenuSubButton asChild isActive={here === href}>
                            <button type="button" onClick={() => go(href)}>
                              <span
                                aria-hidden
                                className={`size-1.5 shrink-0 rounded-full ${STATUS_META[status].dot}`}
                              />
                              <span className="flex-1 truncate">{STATUS_META[status].label}</span>
                              <span className="text-2xs text-ink-3">{counts[status]}</span>
                            </button>
                          </SidebarMenuSubButton>
                        </SidebarMenuSubItem>
                      )
                    })}
                  </SidebarMenuSub>
                </CollapsibleContent>
              </>
            )}
          </SidebarMenuItem>
        </Collapsible>

        {archived > 0 && (
          <SidebarMenuItem>
            <SidebarMenuButton
              isActive={here === archivedHref(project)}
              onClick={() => go(archivedHref(project))}
            >
              <Archive />
              <span>Archived</span>
            </SidebarMenuButton>
            <SidebarMenuBadge>{archived}</SidebarMenuBadge>
          </SidebarMenuItem>
        )}
      </SidebarMenu>
    </SidebarGroup>
  )
}
