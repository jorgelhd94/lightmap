import { Check, ChevronsUpDown, Layers, Plus, Settings2 } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

import { useProjects } from '@/api/queries'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@/components/ui/sidebar'
import { planListHref } from '@/hooks/usePlanFilters'
import { cn } from '@/lib/utils'

interface ProjectSwitcherProps {
  /** Empty means every project at once, which the queue is still useful across. */
  current: string
  counts: Record<string, number>
  onCreate: () => void
}

/**
 * The scope everything below it is read in. A project is not a filter among the others — it is the
 * frame — so it sits above the navigation rather than at the bottom of it, and carries its
 * repository as the second line, which is the thing that tells two checkouts apart.
 */
export function ProjectSwitcher({ current, counts, onCreate }: ProjectSwitcherProps) {
  const navigate = useNavigate()
  const { data: projects } = useProjects()
  const { isMobile, setOpenMobile } = useSidebar()

  const selected = projects?.find((p) => p.id === current)
  const name = selected?.name ?? 'All projects'
  const subtitle = selected?.repo || `${projects?.length ?? 0} projects`

  const go = (projectId: string) => {
    navigate(planListHref([], projectId))
    if (isMobile) setOpenMobile(false)
  }

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <SidebarMenuButton
              size="lg"
              className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
            >
              <Mark name={name} className="size-8 rounded-lg text-sm" />
              <div className="grid flex-1 text-left leading-tight">
                <span className="truncate text-sm font-semibold text-ink">{name}</span>
                <span className="truncate font-mono text-2xs text-ink-3">{subtitle}</span>
              </div>
              <ChevronsUpDown className="ml-auto size-4 text-ink-3" />
            </SidebarMenuButton>
          </DropdownMenuTrigger>

          <DropdownMenuContent
            align="start"
            side={isMobile ? 'bottom' : 'right'}
            sideOffset={4}
            className="w-64"
          >
            <DropdownMenuItem onSelect={() => go('')}>
              <Layers className="size-4" />
              <span className="flex-1">All projects</span>
              {current === '' && <Check className="size-3.5 text-brand-hi" />}
            </DropdownMenuItem>

            {projects && projects.length > 0 && (
              <>
                <DropdownMenuSeparator />
                <DropdownMenuLabel className="text-2xs uppercase tracking-wider text-ink-3">
                  Projects
                </DropdownMenuLabel>
                {projects.map((candidate) => (
                  <DropdownMenuItem key={candidate.id} onSelect={() => go(candidate.id)} className="gap-2">
                    <Mark name={candidate.name} lit={candidate.id === current} />
                    <span className="min-w-0 flex-1 truncate">{candidate.name}</span>
                    <span className="shrink-0 text-2xs text-ink-3">{counts[candidate.id] || ''}</span>
                    {candidate.id === current && <Check className="size-3.5 shrink-0 text-brand-hi" />}
                  </DropdownMenuItem>
                ))}
              </>
            )}

            <DropdownMenuSeparator />
            <DropdownMenuItem onSelect={onCreate}>
              <Plus className="size-4" />
              New project…
            </DropdownMenuItem>
            <DropdownMenuItem
              onSelect={() => {
                navigate('/projects')
                if (isMobile) setOpenMobile(false)
              }}
            >
              <Settings2 className="size-4" />
              Manage projects
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}

/** The project's initial, which is what identifies it once the sidebar collapses to icons. */
export function Mark({
  name,
  lit = true,
  className,
}: {
  name: string
  lit?: boolean
  className?: string
}) {
  return (
    <span
      aria-hidden
      className={cn(
        'grid size-5 shrink-0 place-items-center rounded text-2xs font-semibold',
        lit ? 'bg-brand text-white' : 'bg-raised text-ink-2',
        className,
      )}
    >
      {name.slice(0, 1).toUpperCase()}
    </span>
  )
}
