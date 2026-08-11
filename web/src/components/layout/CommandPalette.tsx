import { GitBranch, Inbox, Layers, Waypoints } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

import { useFlows, usePlans, useProcesses } from '@/api/queries'
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from '@/components/ui/command'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { planListHref } from '@/hooks/usePlanFilters'
import { NEEDS_REVIEW, STATUS_META, STATUS_ORDER } from '@/lib/status'
import { cn } from '@/lib/utils'

interface CommandPaletteProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function CommandPalette({ open, onOpenChange }: CommandPaletteProps) {
  const navigate = useNavigate()
  const project = useCurrentProject()
  const { plans } = usePlans(project ? { project } : {})
  const { data: flows } = useFlows(project)
  const { data: processes } = useProcesses(project)

  const go = (to: string) => {
    onOpenChange(false)
    navigate(to)
  }

  return (
    <CommandDialog
      open={open}
      onOpenChange={onOpenChange}
      title="Search"
      description="Jump to a plan or filter the queue"
      className="top-[18%] max-w-xl translate-y-0 border-line bg-overlay shadow-e3"
    >
      <CommandInput placeholder="Search plans and flows, or jump to a status…" />
      <CommandList className="max-h-[22rem]">
        <CommandEmpty>Nothing matches that.</CommandEmpty>

        <CommandGroup heading="Go to">
          <CommandItem value="review queue inbox" onSelect={() => go(planListHref(NEEDS_REVIEW, project))}>
            <Inbox className="text-ink-3" />
            Review queue
          </CommandItem>
          <CommandItem value="all plans" onSelect={() => go(planListHref([], project))}>
            <Layers className="text-ink-3" />
            All plans
          </CommandItem>
          <CommandItem value="all flows traced" onSelect={() => go('/flows')}>
            <Waypoints className="text-ink-3" />
            All flows
          </CommandItem>
        </CommandGroup>

        {plans && plans.length > 0 && (
          <>
            <CommandSeparator />
            <CommandGroup heading="Plans">
              {plans.map((plan) => {
                const meta = STATUS_META[plan.status]
                return (
                  <CommandItem
                    key={plan.id}
                    value={`${plan.title} ${plan.projectName} ${meta.label}`}
                    onSelect={() => go(`/plans/${plan.id}`)}
                  >
                    <span className={cn('size-1.5 shrink-0 rounded-full', meta.dot)} aria-hidden />
                    <span className="min-w-0 flex-1 truncate">{plan.title}</span>
                    <span className="shrink-0 text-2xs text-ink-3">{plan.projectName}</span>
                  </CommandItem>
                )
              })}
            </CommandGroup>
          </>
        )}

        {processes && processes.length > 0 && (
          <>
            <CommandSeparator />
            <CommandGroup heading="Lifecycles">
              {processes.map((process) => (
                <CommandItem
                  key={process.id}
                  value={`${process.name} ${process.entity}`}
                  onSelect={() => go(`/processes/${process.id}`)}
                >
                  <GitBranch className="text-ink-3" />
                  <span className="min-w-0 flex-1 truncate">{process.name}</span>
                  <span className="shrink-0 font-mono text-2xs text-ink-3">{process.entity}</span>
                </CommandItem>
              ))}
            </CommandGroup>
          </>
        )}

        {flows && flows.length > 0 && (
          <>
            <CommandSeparator />
            <CommandGroup heading="Flows">
              {flows.map((flow) => (
                <CommandItem
                  key={flow.id}
                  value={`${flow.name} ${flow.entry} ${flow.key}`}
                  onSelect={() => go(`/flows/${flow.id}`)}
                >
                  <Waypoints className="text-ink-3" />
                  <span className="min-w-0 flex-1 truncate">{flow.name}</span>
                  <span className="shrink-0 text-2xs text-ink-3">{flow.nodeCount} nodes</span>
                </CommandItem>
              ))}
            </CommandGroup>
          </>
        )}

        <CommandSeparator />
        <CommandGroup heading="Filter by status">
          {STATUS_ORDER.map((status) => {
            const meta = STATUS_META[status]
            return (
              <CommandItem
                key={status}
                value={`status ${meta.label}`}
                onSelect={() => go(planListHref([status], project))}
              >
                <meta.icon className="text-ink-3" />
                {meta.label}
              </CommandItem>
            )
          })}
        </CommandGroup>
      </CommandList>
    </CommandDialog>
  )
}
