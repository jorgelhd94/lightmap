import { Archive, ArchiveRestore, MoreHorizontal, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { useArchivePlan, useDeletePlan, useUnarchivePlan } from '@/api/queries'
import { DeletePlanDialog } from '@/components/plans/DeletePlanDialog'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

interface PlanActionsMenuProps {
  planId: string
  title: string
  archived: boolean
  blockCount: number
  /** A view showing the plan itself cannot stay on one that no longer exists. */
  onDeleted?: () => void
  className?: string
}

/**
 * Archiving, restoring and deleting — the three that never went to MCP, because an agent that
 * could delete the plan you rejected would leave no review loop. Deleting demands an archived
 * plan, which is why it only appears once it is one.
 */
export function PlanActionsMenu({
  planId,
  title,
  archived,
  blockCount,
  onDeleted,
  className,
}: PlanActionsMenuProps) {
  const archive = useArchivePlan(planId)
  const unarchive = useUnarchivePlan(planId)
  const remove = useDeletePlan(planId)
  const [confirming, setConfirming] = useState(false)

  const pending = archive.isPending || unarchive.isPending || remove.isPending

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            variant="ghost"
            size="icon"
            disabled={pending}
            aria-label={`Actions for ${title}`}
            className={cn('size-7 text-ink-3 hover:text-ink', className)}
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
        title={title}
        parts={[`${blockCount} block${blockCount === 1 ? '' : 's'}`, 'every comment on them']}
        open={confirming}
        pending={remove.isPending}
        error={remove.error}
        onOpenChange={setConfirming}
        onConfirm={() =>
          remove.mutate(undefined, {
            onSuccess: () => {
              setConfirming(false)
              toast.success('Plan deleted')
              onDeleted?.()
            },
          })
        }
      />
    </>
  )
}
