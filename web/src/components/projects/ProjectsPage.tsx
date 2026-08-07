import { FolderGit2, MoreHorizontal, Pencil, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { toast } from 'sonner'

import { useDeleteProject, usePlans, useProjects } from '@/api/queries'
import type { Project } from '@/api/types'
import { ErrorState, Spinner } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { ProjectDialog } from '@/components/projects/ProjectDialog'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { planListHref } from '@/hooks/usePlanFilters'
import { relativeTime } from '@/lib/time'

export function ProjectsPage() {
  const { data: projects, isPending, error } = useProjects()
  const { data: plans } = usePlans({})
  const remove = useDeleteProject()

  const [creating, setCreating] = useState(false)
  const [editing, setEditing] = useState<Project | undefined>()

  const counts = countByProject(plans)

  return (
    <div className="flex h-full flex-col bg-canvas">
      <PageHeader
        crumbs={[{ label: "Plans", to: "/plans" }, { label: "Projects" }]}
        actions={
          <Button size="sm" onClick={() => setCreating(true)}>
            <Plus className="size-4" />
            New project
          </Button>
        }
      />

      <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="mx-auto max-w-3xl px-6 py-10">
        <header className="mb-8">
          <h1 className="text-2xl font-semibold text-ink">Projects</h1>
          <p className="mt-1 text-sm text-ink-2">
            Plans are filed under a project. Give one the repository it lives in and the agent
            recognises it on its own.
          </p>
        </header>

        {isPending && <Spinner label="Loading projects" />}
        {error && <ErrorState error={error} />}

        {projects && projects.length === 0 && (
          <div className="rounded-lg border border-dashed border-line px-6 py-12 text-center">
            <FolderGit2 className="mx-auto size-6 text-ink-3" aria-hidden />
            <p className="mt-2 text-sm text-ink-2">No projects yet.</p>
            <p className="mt-1 text-xs text-ink-3">
              The agent can create one too — it asks you first.
            </p>
          </div>
        )}

        <div className="flex flex-col gap-2">
          {projects?.map((project) => (
            <article
              key={project.id}
              className="flex items-start gap-3 rounded-lg border border-line bg-surface p-4"
            >
              <span
                aria-hidden
                className="grid size-8 shrink-0 place-items-center rounded-md bg-brand text-sm font-semibold text-white"
              >
                {project.name.slice(0, 1).toUpperCase()}
              </span>

              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-2">
                  <Link
                    to={planListHref([], project.id)}
                    className="truncate text-sm font-medium text-ink hover:underline"
                  >
                    {project.name}
                  </Link>
                  <span className="shrink-0 text-2xs text-ink-3">
                    {counts[project.id] ?? 0} plan{(counts[project.id] ?? 0) === 1 ? '' : 's'}
                  </span>
                </div>

                {project.description && (
                  <p className="mt-0.5 truncate text-xs text-ink-2">{project.description}</p>
                )}

                <p className="mt-1 truncate font-mono text-2xs text-ink-3">
                  {project.repo || 'no repository — the agent will have to ask'}
                </p>
              </div>

              <span className="shrink-0 text-2xs text-ink-3">{relativeTime(project.updatedAt)}</span>

              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={`Actions for ${project.name}`}
                    className="size-7 shrink-0 text-ink-3 hover:text-ink"
                  >
                    <MoreHorizontal className="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onSelect={() => setEditing(project)}>
                    <Pencil className="size-4" />
                    Edit
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    onSelect={() =>
                      remove.mutate(project.id, {
                        onSuccess: () => toast.success(`Project “${project.name}” deleted`),
                        // The server refuses a project that still holds plans, and says so.
                        onError: (e) => toast.error(e instanceof Error ? e.message : String(e)),
                      })
                    }
                  >
                    <Trash2 className="size-4" />
                    Delete
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </article>
          ))}
        </div>
      </div>
      </div>

      <ProjectDialog open={creating} onOpenChange={setCreating} />
      <ProjectDialog
        open={editing !== undefined}
        project={editing}
        onOpenChange={(open) => !open && setEditing(undefined)}
      />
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
