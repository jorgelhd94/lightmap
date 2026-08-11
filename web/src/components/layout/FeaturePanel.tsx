import { useState } from 'react'
import { useLocation } from 'react-router-dom'

import { usePlanCounts } from '@/api/queries'
import { FlowsNav } from '@/components/layout/FlowsNav'
import { Identity } from '@/components/layout/Identity'
import { PlansNav } from '@/components/layout/PlansNav'
import { ProjectSwitcher } from '@/components/layout/ProjectSwitcher'
import { SearchButton } from '@/components/layout/SearchButton'
import { ProjectDialog } from '@/components/projects/ProjectDialog'
import { Sidebar, SidebarContent, SidebarHeader } from '@/components/ui/sidebar'
import { useCurrentProject } from '@/hooks/useCurrentProject'
import { featureAt } from '@/lib/feature'

/**
 * The menu of whatever the rail has selected, under the two things that hold for every feature:
 * who is acting, and which project is being read. It does not collapse — with the rail beside it
 * there is nothing left to reveal, and a panel that can vanish makes the rail the only navigation.
 */
export function FeaturePanel({ onOpenSearch }: { onOpenSearch: () => void }) {
  const { pathname } = useLocation()
  const project = useCurrentProject()
  const { data: queue } = usePlanCounts(project)
  const [creating, setCreating] = useState(false)

  // Managing projects belongs to no feature, so it keeps the panel it was opened from.
  const feature = featureAt(pathname) ?? 'plans'

  return (
    <Sidebar collapsible="none" className="border-r border-line">
      <SidebarHeader className="gap-2 border-b border-line pb-3">
        <Identity />
        <ProjectSwitcher
          current={project}
          counts={queue?.byProject ?? {}}
          onCreate={() => setCreating(true)}
        />
        <SearchButton onClick={onOpenSearch} />
      </SidebarHeader>

      <SidebarContent>{feature === 'plans' ? <PlansNav /> : <FlowsNav />}</SidebarContent>

      <ProjectDialog open={creating} onOpenChange={setCreating} />
    </Sidebar>
  )
}
