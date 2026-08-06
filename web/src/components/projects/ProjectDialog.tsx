import { useEffect, useState } from 'react'
import { toast } from 'sonner'

import { useCreateProject, useUpdateProject } from '@/api/queries'
import type { Project } from '@/api/types'
import { ErrorState } from '@/components/common/States'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

interface ProjectDialogProps {
  open: boolean
  /** Absent creates; present edits that one. */
  project?: Project
  onOpenChange: (open: boolean) => void
}

const EMPTY = { name: '', description: '', repo: '' }

export function ProjectDialog({ open, project, onOpenChange }: ProjectDialogProps) {
  const create = useCreateProject()
  const update = useUpdateProject()
  const [draft, setDraft] = useState(EMPTY)

  useEffect(() => {
    if (!open) return
    setDraft(
      project
        ? { name: project.name, description: project.description, repo: project.repo }
        : EMPTY,
    )
  }, [open, project])

  const pending = create.isPending || update.isPending
  const ready = draft.name.trim() !== '' && !pending

  const submit = () => {
    const done = {
      onSuccess: () => {
        onOpenChange(false)
        toast.success(project ? 'Project saved' : `Project “${draft.name.trim()}” created`)
      },
    }
    if (project) update.mutate({ id: project.id, draft }, done)
    else create.mutate(draft, done)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="border-line bg-surface sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="text-base">{project ? 'Project settings' : 'New project'}</DialogTitle>
          <DialogDescription className="text-sm">
            Plans are filed under a project. The repository is what lets an agent recognise which
            one it is standing in, so it never has to ask twice.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-3">
          <Field label="Name" hint="What you call it — payments, acme-web.">
            <Input
              autoFocus
              value={draft.name}
              maxLength={80}
              onChange={(e) => setDraft({ ...draft, name: e.target.value })}
              onKeyDown={(e) => e.key === 'Enter' && ready && submit()}
              placeholder="payments"
            />
          </Field>

          <Field
            label="Repository"
            hint="Clone URL or the absolute path of the repository root. Optional, but without it the agent has to ask."
          >
            <Input
              value={draft.repo}
              onChange={(e) => setDraft({ ...draft, repo: e.target.value })}
              placeholder="git@github.com:acme/payments.git"
              className="font-mono text-xs"
            />
          </Field>

          <Field label="Description" hint="One line. Optional.">
            <Input
              value={draft.description}
              maxLength={300}
              onChange={(e) => setDraft({ ...draft, description: e.target.value })}
              placeholder="The payments service and its ledger."
            />
          </Field>
        </div>

        {(create.error || update.error) && <ErrorState error={create.error ?? update.error} />}

        <DialogFooter>
          <Button variant="ghost" disabled={pending} onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button disabled={!ready} onClick={submit}>
            {project ? 'Save' : 'Create project'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint: string
  children: React.ReactNode
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label className="text-xs text-ink-2">{label}</Label>
      {children}
      <p className="text-2xs text-ink-3">{hint}</p>
    </div>
  )
}
