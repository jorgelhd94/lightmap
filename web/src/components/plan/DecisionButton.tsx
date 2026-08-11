import { ChevronDown } from 'lucide-react'
import { useState } from 'react'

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
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { REVIEW_ACTION_META, type ReviewAction } from '@/lib/status'
import { cn } from '@/lib/utils'

interface DecisionButtonProps {
  /** Already filtered to what the server says this reviewer may do, in preference order. */
  actions: ReviewAction[]
  pending: boolean
  error: unknown
  onDecide: (action: ReviewAction) => void
}

/**
 * One primary action with the rest behind a chevron, so the obvious move is one click and the
 * others are still one away. What is offered comes from the plan's action flags, never from the
 * status read a second time here.
 */
export function DecisionButton({ actions, pending, error, onDecide }: DecisionButtonProps) {
  const [confirming, setConfirming] = useState<ReviewAction | null>(null)

  const [primary, ...rest] = actions
  if (!primary) return null

  const meta = REVIEW_ACTION_META[primary]
  const run = (action: ReviewAction) => {
    if (REVIEW_ACTION_META[action].confirm) setConfirming(action)
    else onDecide(action)
  }

  return (
    <>
      <div className="flex items-center">
        <Button
          size="sm"
          disabled={pending}
          onClick={() => run(primary)}
          className={cn(meta.solid, rest.length > 0 && 'rounded-r-none')}
        >
          <meta.icon className="size-4" aria-hidden />
          {meta.label}
        </Button>

        {rest.length > 0 && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                size="sm"
                disabled={pending}
                aria-label="Other decisions"
                // A hairline of the page shows between the halves, so the split reads as a split.
                className={cn(meta.solid, 'ml-px rounded-l-none px-1.5')}
              >
                <ChevronDown className="size-4" aria-hidden />
              </Button>
            </DropdownMenuTrigger>

            <DropdownMenuContent align="end" className="w-56">
              {rest.map((action) => {
                const other = REVIEW_ACTION_META[action]
                return (
                  <DropdownMenuItem
                    key={action}
                    variant={other.confirm ? 'destructive' : 'default'}
                    onSelect={() => run(action)}
                  >
                    <other.icon className="size-4" aria-hidden />
                    {other.label}
                  </DropdownMenuItem>
                )
              })}
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>

      <AlertDialog open={confirming !== null} onOpenChange={(open) => !open && setConfirming(null)}>
        <AlertDialogContent className="border-line bg-surface">
          {confirming && (
            <>
              <AlertDialogHeader>
                <AlertDialogTitle className="text-base">
                  {REVIEW_ACTION_META[confirming].confirm?.title}
                </AlertDialogTitle>
                <AlertDialogDescription className="text-sm">
                  {REVIEW_ACTION_META[confirming].confirm?.body}
                </AlertDialogDescription>
              </AlertDialogHeader>

              {error ? <ErrorState error={error} /> : null}

              <AlertDialogFooter>
                <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
                <AlertDialogAction
                  variant="destructive"
                  disabled={pending}
                  onClick={(event) => {
                    event.preventDefault()
                    onDecide(confirming)
                  }}
                >
                  {REVIEW_ACTION_META[confirming].confirm?.action}
                </AlertDialogAction>
              </AlertDialogFooter>
            </>
          )}
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
