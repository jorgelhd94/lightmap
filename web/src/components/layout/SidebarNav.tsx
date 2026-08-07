import { Archive, ChevronRight, FolderGit2, Inbox, Layers, Plus, Search } from 'lucide-react'
import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'

import { usePlans, useProjects } from '@/api/queries'
import type { PlanStatus } from '@/api/types'
import { BrandMark } from '@/components/layout/BrandMark'
import { Mark, ProjectSwitcher } from '@/components/layout/ProjectSwitcher'
import { UserMenu } from '@/components/layout/UserMenu'
import { ProjectDialog } from '@/components/projects/ProjectDialog'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarRail,
  SidebarSeparator,
  useSidebar,
} from '@/components/ui/sidebar'
import { archivedHref, planListHref, usePlanFilters } from '@/hooks/usePlanFilters'
import { NEEDS_REVIEW, STATUS_META, STATUS_ORDER } from '@/lib/status'

export function SidebarNav({ onOpenSearch }: { onOpenSearch: () => void }) {
  const { project } = usePlanFilters()
  const scope = project ? { project } : {}
  const { data: plans } = usePlans(scope)
  const { data: archived } = usePlans({ ...scope, archived: true })
  const { data: allPlans } = usePlans({})
  const { data: projects } = useProjects()
  const { pathname, search } = useLocation()
  const navigate = useNavigate()
  const { isMobile, setOpenMobile } = useSidebar()

  const [creating, setCreating] = useState(false)

  const counts = countByStatus(plans)
  const perProject = countByProject(allPlans)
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
    <Sidebar collapsible="icon">
      <SidebarHeader className="gap-2">
        <div className="flex h-8 items-center px-2 group-data-[collapsible=icon]:hidden">
          <BrandMark className="min-w-0 flex-1" />
        </div>
        <ProjectSwitcher current={project} counts={perProject} onCreate={() => setCreating(true)} />
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Review</SidebarGroupLabel>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton tooltip="Search plans · ⌘K" onClick={onOpenSearch}>
                <Search />
                <span>Search plans</span>
              </SidebarMenuButton>
            </SidebarMenuItem>

            <SidebarMenuItem>
              <SidebarMenuButton
                tooltip="Review queue"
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
                  tooltip="All plans"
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
                        className="absolute right-1 top-1 flex size-6 items-center justify-center rounded-md text-ink-3 transition-transform hover:bg-sidebar-accent hover:text-ink group-data-[collapsible=icon]:hidden group-data-[state=open]/collapsible:rotate-90"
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

            {archived && archived.length > 0 && (
              <SidebarMenuItem>
                <SidebarMenuButton
                  tooltip="Archived"
                  isActive={here === archivedHref(project)}
                  onClick={() => go(archivedHref(project))}
                >
                  <Archive />
                  <span>Archived</span>
                </SidebarMenuButton>
                <SidebarMenuBadge>{archived.length}</SidebarMenuBadge>
              </SidebarMenuItem>
            )}
          </SidebarMenu>
        </SidebarGroup>

        <SidebarSeparator />

        <SidebarGroup className="group-data-[collapsible=icon]:hidden">
          <SidebarGroupLabel>Projects</SidebarGroupLabel>
          <SidebarMenu>
            {projects?.slice(0, 5).map((candidate) => (
              <SidebarMenuItem key={candidate.id}>
                <SidebarMenuButton
                  isActive={candidate.id === project}
                  title={candidate.repo || candidate.name}
                  onClick={() => go(planListHref([], candidate.id))}
                >
                  <Mark name={candidate.name} lit={candidate.id === project} />
                  <span>{candidate.name}</span>
                </SidebarMenuButton>
                {perProject[candidate.id] ? (
                  <SidebarMenuBadge>{perProject[candidate.id]}</SidebarMenuBadge>
                ) : null}
              </SidebarMenuItem>
            ))}

            <SidebarMenuItem>
              <SidebarMenuButton className="text-ink-3" onClick={() => setCreating(true)}>
                <Plus />
                <span>New project</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
            <SidebarMenuItem>
              <SidebarMenuButton
                className="text-ink-3"
                isActive={pathname === '/projects'}
                onClick={() => go('/projects')}
              >
                <FolderGit2 />
                <span>Manage projects</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <UserMenu />
      </SidebarFooter>

      <SidebarRail />
      <ProjectDialog open={creating} onOpenChange={setCreating} />
    </Sidebar>
  )
}

function countByProject(plans?: { projectId: string }[]): Record<string, number> {
  const counts: Record<string, number> = {}
  for (const plan of plans ?? []) {
    counts[plan.projectId] = (counts[plan.projectId] ?? 0) + 1
  }
  return counts
}

function countByStatus(plans?: { status: PlanStatus }[]): Partial<Record<PlanStatus, number>> {
  const counts: Partial<Record<PlanStatus, number>> = {}
  for (const plan of plans ?? []) {
    counts[plan.status] = (counts[plan.status] ?? 0) + 1
  }
  return counts
}
