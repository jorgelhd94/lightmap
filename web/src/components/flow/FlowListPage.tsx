import { GitBranch, Route, Waypoints } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useFlows, useProcesses } from '@/api/queries'
import { EmptyState, ErrorState } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { relativeTime } from '@/lib/time'

/** The picker. Not a map you read — the way you choose which process to open. */
export function FlowListPage() {
  const project = useCurrentProject()
  const { data: processes } = useProcesses(project)
  const { data: flows, isPending, error } = useFlows(project)

  // A flow that belongs to a lifecycle is reached through it, or the list says the same thing
  // twice and neither entry tells you it is part of something longer.
  const loose = flows?.filter((f) => !f.processId) ?? []
  const empty = !isPending && (processes?.length ?? 0) === 0 && loose.length === 0

  return (
    <div className="flex h-full flex-col">
      <PageHeader crumbs={[{ label: 'Flows' }]} />

      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-5xl space-y-6 px-6 pb-16 pt-6">
          {error && <ErrorState error={error} />}

          {empty && (
            <EmptyState
              icon={Waypoints}
              title="Nothing traced yet"
              hint="An agent records a lifecycle with create_process and each of its paths with create_flow — every step citing the code that put it there."
            />
          )}

          {processes && processes.length > 0 && (
            <Section title="Lifecycles" hint="A thing and every trigger that moves it">
              {processes.map((p) => (
                <Row
                  key={p.id}
                  to={`/processes/${p.id}`}
                  icon={GitBranch}
                  accent="text-brand-hi"
                  name={p.name}
                  sub={p.entity}
                  meta={`${p.stateCount} states · ${p.flowCount} flows`}
                  when={p.updatedAt}
                />
              ))}
            </Section>
          )}

          {loose.length > 0 && (
            <Section title="Flows" hint="One path, on its own">
              {loose.map((f) => (
                <Row
                  key={f.id}
                  to={`/flows/${f.id}`}
                  icon={Waypoints}
                  accent="text-flow"
                  name={f.name}
                  sub={f.entry}
                  meta={`${f.nodeCount} steps`}
                  when={f.updatedAt}
                />
              ))}
            </Section>
          )}
        </div>
      </div>
    </div>
  )
}

function Section({
  title,
  hint,
  children,
}: {
  title: string
  hint: string
  children: React.ReactNode
}) {
  return (
    <section className="space-y-2">
      <div className="flex items-baseline gap-2 px-0.5">
        <h2 className="text-xs font-medium uppercase tracking-wider text-ink-3">{title}</h2>
        <span className="text-2xs text-ink-3">{hint}</span>
      </div>
      <div className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface shadow-e1">
        {children}
      </div>
    </section>
  )
}

function Row({
  to,
  icon: Icon,
  accent,
  name,
  sub,
  meta,
  when,
}: {
  to: string
  icon: typeof Waypoints
  accent: string
  name: string
  sub: string
  meta: string
  when: string
}) {
  return (
    <Link to={to} className="group flex items-center gap-4 px-4 py-3 transition-colors hover:bg-raised/45">
      <Icon className={`size-4 shrink-0 ${accent}`} aria-hidden />
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium text-ink group-hover:text-white">
          {name}
        </span>
        <span className="mt-0.5 flex items-center gap-1.5 truncate font-mono text-2xs text-ink-3">
          <Route className="size-3 shrink-0" aria-hidden />
          {sub}
        </span>
      </span>
      <span className="shrink-0 text-2xs text-ink-3">{meta}</span>
      <span className="hidden shrink-0 text-2xs text-ink-3 sm:inline">{relativeTime(when)}</span>
    </Link>
  )
}
