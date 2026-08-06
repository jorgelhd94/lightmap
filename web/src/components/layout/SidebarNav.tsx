import { Archive, Inbox, Layers, PanelLeftClose, Plug, Search } from 'lucide-react'
import { useLocation } from 'react-router-dom'

import { usePlans, useProjects } from '@/api/queries'
import type { PlanStatus } from '@/api/types'
import { BrandMark } from '@/components/layout/BrandMark'
import { NavItem } from '@/components/layout/NavItem'
import { UserMenu } from '@/components/layout/UserMenu'
import { Skeleton } from '@/components/ui/skeleton'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { archivedHref, planListHref, usePlanFilters } from '@/hooks/usePlanFilters'
import { NEEDS_REVIEW, STATUS_META, STATUS_ORDER } from '@/lib/status'

function SectionLabel({ children }: { children: string }) {
  return (
    <p className="px-2.5 pb-1 pt-4 text-2xs font-medium uppercase tracking-wider text-ink-3/80">
      {children}
    </p>
  )
}

interface SidebarNavProps {
  onOpenSearch: () => void
  onNavigate?: () => void
  onCollapse?: () => void
}

export function SidebarNav({ onOpenSearch, onNavigate, onCollapse }: SidebarNavProps) {
  const { project } = usePlanFilters()
  const scope = project ? { project } : {}
  const { data: plans, isPending } = usePlans(scope)
  const { data: archived } = usePlans({ ...scope, archived: true })
  const { data: allPlans } = usePlans({})
  const { data: projects } = useProjects()
  const { pathname, search } = useLocation()

  const counts = countByStatus(plans)
  const perProject = countByProject(allPlans)
  const inbox = NEEDS_REVIEW.reduce((total, status) => total + (counts[status] ?? 0), 0)
  const activeHref = `${pathname}${search}`

  return (
    <div className="flex h-full flex-col">
      <div className="flex h-14 shrink-0 items-center gap-2 pl-4 pr-2">
        <BrandMark className="min-w-0 flex-1" />
        {onCollapse && (
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                type="button"
                onClick={onCollapse}
                className="shrink-0 rounded-md p-1.5 text-ink-3 transition-colors hover:bg-raised hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <PanelLeftClose className="size-4" />
                <span className="sr-only">Hide navigation</span>
              </button>
            </TooltipTrigger>
            <TooltipContent side="right">Hide navigation · ⌘B</TooltipContent>
          </Tooltip>
        )}
      </div>

      <div className="px-2.5 pb-2">
        <button
          type="button"
          onClick={onOpenSearch}
          className="flex h-8 w-full items-center gap-2 rounded-md border border-line bg-sunken px-2.5 text-sm text-ink-3 transition-colors hover:border-line-strong hover:text-ink-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Search className="size-3.5 shrink-0" />
          <span className="flex-1 text-left">Search plans</span>
          <kbd className="rounded border border-line bg-raised px-1 font-sans text-2xs text-ink-3">
            ⌘K
          </kbd>
        </button>
      </div>

      <nav className="min-h-0 flex-1 overflow-y-auto px-2.5 pb-4" aria-label="Main">
        <div className="space-y-0.5">
          <NavItem
            to={planListHref(NEEDS_REVIEW, project)}
            icon={Inbox}
            label="Review queue"
            count={inbox}
            countClassName={inbox > 0 ? 'bg-brand-soft text-brand-hi' : undefined}
            active={activeHref === planListHref(NEEDS_REVIEW, project)}
            onNavigate={onNavigate}
          />
          <NavItem
            to={planListHref([], project)}
            icon={Layers}
            label="All plans"
            count={plans?.length}
            active={activeHref === planListHref([], project)}
            onNavigate={onNavigate}
          />
          {archived && archived.length > 0 && (
            <NavItem
              to={archivedHref(project)}
              icon={Archive}
              label="Archived"
              count={archived.length}
              active={activeHref === archivedHref(project)}
              onNavigate={onNavigate}
            />
          )}
        </div>

        <SectionLabel>Status</SectionLabel>
        <div className="space-y-0.5">
          {isPending
            ? Array.from({ length: 4 }, (_, index) => (
                <Skeleton key={index} className="h-8 w-full rounded-md" />
              ))
            : STATUS_ORDER.filter((status) => (counts[status] ?? 0) > 0).map((status) => {
                const href = planListHref([status], project)
                return (
                  <NavItem
                    key={status}
                    to={href}
                    icon={STATUS_META[status].icon}
                    label={STATUS_META[status].label}
                    count={counts[status]}
                    active={activeHref === href}
                    onNavigate={onNavigate}
                  />
                )
              })}
        </div>

        {projects && projects.length > 0 && (
          <>
            <SectionLabel>Projects</SectionLabel>
            <div className="space-y-0.5">
              {projects.map((candidate) => {
                const selected = candidate.id === project
                return (
                  <NavItem
                    key={candidate.id}
                    // Clicking the scope you are already in is how you get back out of it.
                    to={planListHref([], selected ? '' : candidate.id)}
                    icon={Plug}
                    label={candidate.name}
                    title={candidate.repo || candidate.name}
                    count={perProject[candidate.id]}
                    active={selected}
                    onNavigate={onNavigate}
                  />
                )
              })}
            </div>
          </>
        )}
      </nav>

      <div className="shrink-0 border-t border-line px-2.5 py-2">
        <UserMenu />
      </div>
    </div>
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
