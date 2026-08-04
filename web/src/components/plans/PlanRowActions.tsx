import { Archive, ArchiveRestore, MoreHorizontal, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { useArchivePlan, useDeletePlan, useUnarchivePlan } from '@/api/queries'
import type { PlanSummary } from '@/api/types'
import { DeletePlanDialog } from '@/components/plans/DeletePlanDialog'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

export function PlanRowActions({ plan }: { plan: PlanSummary }) {
  const archive = useArchivePlan(plan.id)
  const unarchive = useUnarchivePlan(plan.id)
  const remove = useDeletePlan(plan.id)
  const [confirming, setConfirming] = useState(false)

  const archived = Boolean(plan.archivedAt)
  const pending = archive.isPending || unarchive.isPending || remove.isPending

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            variant="ghost"
            size="icon"
            disabled={pending}
            aria-label={`Actions for ${plan.title}`}
            className="size-7 text-ink-3 opacity-0 hover:text-ink focus-visible:opacity-100 group-hover:opacity-100 data-[state=open]:opacity-100"
          >
            <MoreHorizontal className="size-4" />
          </Button>
        </DropdownMenuTrigger>

        <DropdownMenuContent align="end">
          {archived ? (
            <>
              <DropdownMenuItem
                onSelect={() =>
                  unarchive.mutate(undefined, {
                    onSuccess: () => toast.success('Plan restored'),
                    onError: (error) => toast.error(String(error)),
                  })
                }
              >
                <ArchiveRestore className="size-4" />
                Restore
              </DropdownMenuItem>
              <DropdownMenuItem variant="destructive" onSelect={() => setConfirming(true)}>
                <Trash2 className="size-4" />
                Delete permanently
              </DropdownMenuItem>
            </>
          ) : (
            <DropdownMenuItem
              onSelect={() =>
                archive.mutate(undefined, {
                  onSuccess: () => toast.success('Plan archived'),
                  onError: (error) => toast.error(String(error)),
                })
              }
            >
              <Archive className="size-4" />
              Archive
            </DropdownMenuItem>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      <DeletePlanDialog
        title={plan.title}
        parts={[`${plan.blockCount} block${plan.blockCount === 1 ? '' : 's'}`, 'every comment on them']}
        open={confirming}
        pending={remove.isPending}
        error={remove.error}
        onOpenChange={setConfirming}
        onConfirm={() =>
          remove.mutate(undefined, {
            onSuccess: () => {
              setConfirming(false)
              toast.success('Plan deleted')
            },
          })
        }
      />
    </>
  )
}
