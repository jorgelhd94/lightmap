import { MessageSquare } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'

import { useDecidePlan, usePublishPlan } from '@/api/queries'
import type { Plan, PlanActions } from '@/api/types'
import { DecisionButton } from '@/components/plan/DecisionButton'
import { LanguageBadge } from '@/components/plan/LanguageBadge'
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

  const offered = REVIEW_ACTION_ORDER.filter((action) => plan.actions[FLAG_OF[action]])
  const pending = decide.isPending || publish.isPending

  const run = (action: ReviewAction) => {
    const done = {
      onSuccess: () => toast.success(`${REVIEW_ACTION_META[action].label} — done`),
      onError: (error: unknown) => toast.error(error instanceof Error ? error.message : String(error)),
    }
    if (action === 'publish') publish.mutate(undefined, done)
    else decide.mutate(action, done)
  }

  const unresolved = plan.comments.filter((comment) => !comment.resolved).length

  return (
    <div className="flex items-center gap-2">
      <Button
        variant="ghost"
        size="sm"
        aria-label={`${commentsOpen ? 'Hide' : 'Show'} comments`}
        aria-pressed={commentsOpen}
        onClick={onToggleComments}
        className={cn('px-2 text-ink-3 hover:text-ink', commentsOpen && 'bg-raised text-ink')}
      >
        <MessageSquare className="size-4" aria-hidden />
        {unresolved > 0 && (
          <span className="rounded bg-question-soft px-1 text-2xs font-medium text-question">
            {unresolved}
          </span>
        )}
      </Button>

      <StatusBadge status={plan.status} />
      <LanguageBadge language={plan.language} />

      <DecisionButton
        actions={offered}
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
