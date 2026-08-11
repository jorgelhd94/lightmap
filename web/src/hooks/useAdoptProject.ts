import { useEffect } from 'react'

import { useStoredState } from '@/hooks/useStoredState'

const anyProject = (value: string): value is string => value.length > 0

/**
 * Opening something by URL moves the app to the project it belongs to.
 *
 * The app looks at exactly one project, and a link to a flow says nothing about which one is
 * selected — so without this the sidebar keeps showing another project's tree while the page in
 * front of you belongs to a different one, and the thing you are reading is not in the index.
 */
export function useAdoptProject(projectID: string | undefined) {
  const [, remember] = useStoredState('lightmap.project', '', anyProject)

  useEffect(() => {
    if (projectID) remember(projectID)
  }, [projectID, remember])
}
