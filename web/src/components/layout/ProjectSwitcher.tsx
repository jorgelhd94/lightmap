import { Check, ChevronsUpDown, Layers, Plus, Settings2 } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

import { useProjects } from '@/api/queries'
import type { Project } from '@/api/types'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { planListHref } from '@/hooks/usePlanFilters'
import { cn } from '@/lib/utils'

interface ProjectSwitcherProps {
  /** Empty means every project at once, which the queue is still useful across. */
  current: string
  counts: Record<string, number>
  onNavigate?: () => void
  onCreate: () => void
}

/**
 * The scope everything below it is read in. A project is not a filter among the others any more —
 * it is the frame — so it sits above the navigation rather than at the bottom of it.
 */
export function ProjectSwitcher({ current, counts, onNavigate, onCreate }: ProjectSwitcherProps) {
  const navigate = useNavigate()
  const { data: projects } = useProjects()

  const selected = projects?.find((p) => p.id === current)
  const label = selected?.name ?? 'All projects'

  const go = (projectId: string) => {
    navigate(planListHref([], projectId))
    onNavigate?.()
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="flex h-9 w-full items-center gap-2 rounded-md px-2 text-left transition-colors hover:bg-raised focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
        <span
          aria-hidden
          className="grid size-5 shrink-0 place-items-center rounded bg-brand text-2xs font-semibold text-white"
        >
          {label.slice(0, 1).toUpperCase()}
        </span>
        <span className="min-w-0 flex-1 truncate text-sm font-medium text-ink">{label}</span>
        <ChevronsUpDown className="size-3.5 shrink-0 text-ink-3" />
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start" className="w-64">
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
              <Row
                key={candidate.id}
                project={candidate}
                count={counts[candidate.id] ?? 0}
                selected={candidate.id === current}
                onSelect={() => go(candidate.id)}
              />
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
            onNavigate?.()
          }}
        >
          <Settings2 className="size-4" />
          Manage projects
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function Row({
  project,
  count,
  selected,
  onSelect,
}: {
  project: Project
  count: number
  selected: boolean
  onSelect: () => void
}) {
  return (
    <DropdownMenuItem onSelect={onSelect} className="gap-2">
      <span
        aria-hidden
        className={cn(
          'grid size-5 shrink-0 place-items-center rounded text-2xs font-semibold',
          selected ? 'bg-brand text-white' : 'bg-raised text-ink-2',
        )}
      >
        {project.name.slice(0, 1).toUpperCase()}
      </span>
      <span className="min-w-0 flex-1 truncate">{project.name}</span>
      <span className="shrink-0 text-2xs text-ink-3">{count || ''}</span>
      {selected && <Check className="size-3.5 shrink-0 text-brand-hi" />}
    </DropdownMenuItem>
  )
}
