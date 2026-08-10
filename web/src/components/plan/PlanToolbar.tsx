import { MessageSquare } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'

import { useDecidePlan, usePublishPlan } from '@/api/queries'
import type { Plan, PlanActions } from '@/api/types'
import { DecisionButton } from '@/components/plan/DecisionButton'
import { PlanActionsMenu } from '@/components/plans/PlanActionsMenu'
import { StatusBadge } from '@/components/plans/StatusBadge'
import { Button } from '@/components/ui/button'
import { REVIEW_ACTION_META, REVIEW_ACTION_ORDER, type ReviewAction } from '@/lib/status'
import { cn } from '@/lib/utils'

const FLAG_OF: Record<ReviewAction, keyof PlanActions> = {
  publish: 'canPublish',
  approve: 'canApprove',
  request_changes: 'canRequestChanges',
  done: 'canMarkDone',
  reject: 'canReject',
}

interface PlanToolbarProps {
  plan: Plan
  commentsOpen: boolean
  onToggleComments: () => void
}

/** Where the plan stands and what a reviewer can do about it, in the row above the document. */
export function PlanToolbar({ plan, commentsOpen, onToggleComments }: PlanToolbarProps) {
  const navigate = useNavigate()
  const decide = useDecidePlan(plan.id)
  const publish = usePublishPlan(plan.id)

  const unresolved = plan.comments.filter((comment) => !comment.resolved).length

  const offered = REVIEW_ACTION_ORDER.filter((action) => plan.actions[FLAG_OF[action]])
  // Open feedback takes the primary slot away from approve: the one-click move must not be to
  // approve past unanswered comments. The action itself stays offered, behind the chevron.
  const lead = unresolved > 0 ? offered.find((action) => action !== 'approve') : offered[0]
  const actions = lead ? [lead, ...offered.filter((action) => action !== lead)] : offered

  const pending = decide.isPending || publish.isPending

  const run = (action: ReviewAction) => {
    const done = {
      onSuccess: () => toast.success(`${REVIEW_ACTION_META[action].label} — done`),
      onError: (error: unknown) => toast.error(error instanceof Error ? error.message : String(error)),
    }
    if (action === 'publish') publish.mutate(undefined, done)
    else decide.mutate(action, done)
  }

  return (
    <div className="flex items-center gap-2">
      <Button
        variant="ghost"
        size="sm"
        aria-label={`${commentsOpen ? 'Hide' : 'Show'} comments`}
        aria-pressed={commentsOpen}
        onClick={onToggleComments}
        className={cn(
          'gap-1.5 border border-line bg-surface px-2.5 text-ink-2 shadow-e1 hover:border-line-strong hover:bg-raised hover:text-ink',
          commentsOpen && 'border-line-strong bg-raised text-ink',
        )}
      >
        <MessageSquare className="size-4" aria-hidden />
        Comments
        {/* Recessed rather than tinted: an accent here reads as a second status beside the real one. */}
        {unresolved > 0 && (
          <span className="rounded bg-canvas px-1 text-2xs font-medium tabular-nums text-ink-2">
            {unresolved}
          </span>
        )}
      </Button>

      <StatusBadge status={plan.status} />

      <DecisionButton
        actions={actions}
        pending={pending}
        error={decide.error ?? publish.error}
        onDecide={run}
      />

      <PlanActionsMenu
        planId={plan.id}
        title={plan.title}
        archived={Boolean(plan.archivedAt)}
        blockCount={plan.blocks.length}
        onDeleted={() => navigate('/plans')}
      />
    </div>
  )
}
