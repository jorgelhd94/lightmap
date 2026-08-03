import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CircleSlash,
  ClipboardCopy,
  Download,
  FileText,
  Lock,
  MessageSquarePlus,
  MoreHorizontal,
  Send,
  Trash2,
} from 'lucide-react'
import { Link } from 'react-router-dom'

import type { Decision, Plan } from '@/api/types'
import { LanguageBadge } from '@/components/plan/LanguageBadge'
import { StatusBadge } from '@/components/plans/StatusBadge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { usePlanExport } from '@/hooks/usePlanExport'
import { relativeTime } from '@/lib/time'

interface PlanHeaderProps {
  plan: Plan
  pending: boolean
  onPublish: () => void
  onDecide: (decision: Decision) => void
  onComment: () => void
  unresolved: number
  onArchive: () => void
  onUnarchive: () => void
  onDelete: () => void
  onEditMarkdown: () => void
}

export function PlanHeader({
  plan,
  pending,
  onPublish,
  onDecide,
  onComment,
  unresolved,
  onArchive,
  onUnarchive,
  onDelete,
  onEditMarkdown,
}: PlanHeaderProps) {
  const { actions } = plan
  const locked = !actions.canEditBlocks && !actions.canUnarchive
  const exportPlan = usePlanExport(plan.id, plan.title)

  return (
    <header className="shrink-0 border-b border-line bg-surface/70 backdrop-blur">
      <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center gap-x-4 gap-y-3 px-6 py-3">
        <div className="flex min-w-0 flex-1 items-start gap-3">
          <Button
            asChild
            variant="ghost"
            size="icon"
            className="mt-0.5 size-7 shrink-0 text-ink-3 hover:text-ink"
          >
            <Link to="/plans" aria-label="Back to plans">
              <ArrowLeft className="size-4" />
            </Link>
          </Button>

          <div className="min-w-0">
            <div className="flex min-w-0 flex-wrap items-center gap-2">
              <h1
                lang={plan.language || undefined}
                className="truncate text-base font-semibold tracking-tight text-ink"
              >
                {plan.title}
              </h1>
              <StatusBadge status={plan.status} compact />
              <LanguageBadge language={plan.language} />
              {actions.canUnarchive && (
                <span className="inline-flex items-center gap-1 rounded-md border border-line bg-raised px-1.5 py-0.5 text-2xs text-ink-2">
                  <Archive className="size-3" aria-hidden />
                  Archived
                </span>
              )}
              {locked && (
                <Tooltip>
                  <TooltipTrigger asChild>
                    <span className="inline-flex items-center gap-1 rounded-md border border-line bg-raised px-1.5 py-0.5 text-2xs text-ink-3">
                      <Lock className="size-3" aria-hidden />
                      Locked
                    </span>
                  </TooltipTrigger>
                  <TooltipContent>
                    A decided plan is read-only: neither the agent nor a reviewer can rewrite its
                    blocks.
                  </TooltipContent>
                </Tooltip>
              )}
            </div>

            <p className="mt-1 truncate text-xs text-ink-3">
              <span className="text-ink-2">{plan.sourceName}</span> · {plan.createdByName ||
                plan.createdBy}{' '}
              · updated {relativeTime(plan.updatedAt)}
              {plan.agentSession && (
                <>
                  {' '}
                  · <span className="font-mono">{plan.agentSession}</span>
                </>
              )}
            </p>
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          {actions.canComment && (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button variant="ghost" size="sm" className="gap-1.5 text-ink-2" onClick={onComment}>
                  <MessageSquarePlus className="size-4" />
                  <span className="hidden sm:inline">Comment</span>
                  {unresolved > 0 && (
                    <span className="tabular rounded bg-brand-soft px-1.5 text-2xs font-medium text-brand-hi">
                      {unresolved}
                    </span>
                  )}
                </Button>
              </TooltipTrigger>
              <TooltipContent>Comment on the plan as a whole</TooltipContent>
            </Tooltip>
          )}
          {actions.canPublish && (
            <Button size="sm" disabled={pending} onClick={onPublish}>
              <Send className="size-3.5" />
              Send for review
            </Button>
          )}
          {actions.canRequestChanges && (
            <Button variant="secondary" size="sm" disabled={pending} onClick={() => onDecide('request_changes')}>
              Request changes
            </Button>
          )}
          {actions.canApprove && (
            <Button size="sm" disabled={pending} onClick={() => onDecide('approve')}>
              Approve
            </Button>
          )}
          {actions.canMarkDone && (
            <Button size="sm" disabled={pending} onClick={() => onDecide('done')}>
              Mark done
            </Button>
          )}

          {actions.canUnarchive && (
            <Button variant="secondary" size="sm" disabled={pending} onClick={onUnarchive}>
              <ArchiveRestore className="size-3.5" />
              Restore
            </Button>
          )}
          {actions.canDelete && (
            <Button
              variant="outline"
              size="sm"
              disabled={pending}
              onClick={onDelete}
              className="border-danger/40 text-danger hover:bg-danger-soft hover:text-danger"
            >
              <Trash2 className="size-3.5" />
              Delete
            </Button>
          )}

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon" className="size-8" disabled={pending}>
                <MoreHorizontal className="size-4" />
                <span className="sr-only">More actions</span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {actions.canEditBlocks && (
                <>
                  <DropdownMenuItem onSelect={onEditMarkdown}>
                    <FileText className="size-4" />
                    Edit as markdown
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                </>
              )}
              <DropdownMenuItem disabled={exportPlan.pending} onSelect={exportPlan.copy}>
                <ClipboardCopy className="size-4" />
                Copy as markdown
              </DropdownMenuItem>
              <DropdownMenuItem disabled={exportPlan.pending} onSelect={exportPlan.download}>
                <Download className="size-4" />
                Download .md
              </DropdownMenuItem>

              {(actions.canArchive || actions.canReject) && <DropdownMenuSeparator />}
              {actions.canArchive && (
                <DropdownMenuItem onSelect={onArchive}>
                  <Archive className="size-4" />
                  Archive plan
                </DropdownMenuItem>
              )}
              {actions.canReject && (
                <DropdownMenuItem variant="destructive" onSelect={() => onDecide('reject')}>
                  <CircleSlash className="size-4" />
                  Reject plan
                </DropdownMenuItem>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  )
}
