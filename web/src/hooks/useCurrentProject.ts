import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'

import { useProjects } from '@/api/queries'
import { usePlanFilters } from '@/hooks/usePlanFilters'
import { useStoredState } from '@/hooks/useStoredState'

const anyProject = (value: string): value is string => value.length > 0

/**
 * The one project everything below is read in. A plan belongs to a project, so there is no "all of
 * them" to fall back to: the URL decides, and when it says nothing the last one used wins. The list
 * writes its choice back into the address so a link carries the same scope the screen shows.
 *
 * Empty only while the projects load, or before the first one exists.
 */
export function useCurrentProject(): string {
  const { project, setProject } = usePlanFilters()
  const { data: projects } = useProjects()
  const [remembered, remember] = useStoredState('lightmap.project', '', anyProject)
  const { pathname } = useLocation()

  const has = (id: string) => Boolean(id) && Boolean(projects?.some((p) => p.id === id))
  const known = has(project) ? project : ''
  const current = known || (has(remembered) ? remembered : (projects?.[0]?.id ?? ''))

  useEffect(() => {
    if (known && known !== remembered) remember(known)
  }, [known, remembered, remember])

  useEffect(() => {
    // Only the list carries the scope in its address; a plan is found by its own id.
    if (known || !current || pathname !== '/plans') return
    setProject(current)
  }, [known, current, pathname, setProject])

  return current
}
