import type { Plan } from '@/api/types'
import { ErrorState } from '@/components/common/States'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'

interface DeletePlanDialogProps {
  plan: Plan
  open: boolean
  pending: boolean
  error: unknown
  onConfirm: () => void
  onOpenChange: (open: boolean) => void
}

export function DeletePlanDialog({
  plan,
  open,
  pending,
  error,
  onConfirm,
  onOpenChange,
}: DeletePlanDialogProps) {
  const comments = plan.comments.length

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent className="border-line bg-surface">
        <AlertDialogHeader>
          <AlertDialogTitle className="text-base">Delete this plan for good?</AlertDialogTitle>
          <AlertDialogDescription className="space-y-2 text-sm">
            <span className="block">
              <span className="font-medium text-ink">{plan.title}</span> and everything anchored to
              it goes: {plan.steps.length} step{plan.steps.length === 1 ? '' : 's'},{' '}
              {plan.blocks.length} block{plan.blocks.length === 1 ? '' : 's'}
              {comments > 0 && <> and {comments} comment{comments === 1 ? '' : 's'}</>}.
            </span>
            <span className="block">
              This cannot be undone. Leaving it archived keeps the record without it being in the
              way.
            </span>
          </AlertDialogDescription>
        </AlertDialogHeader>

        {error ? <ErrorState error={error} /> : null}

        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Keep it archived</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={pending}
            onClick={(event) => {
              event.preventDefault()
              onConfirm()
            }}
          >
            {pending ? 'Deleting…' : 'Delete permanently'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
