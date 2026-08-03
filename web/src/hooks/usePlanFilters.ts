import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'

import type { PlanStatus } from '@/api/types'
import { STATUS_META } from '@/lib/status'

const VALID = new Set(Object.keys(STATUS_META) as PlanStatus[])

/** Filters live in the URL so a filtered queue can be linked to and survives a back button. */
export function usePlanFilters() {
  const [params, setParams] = useSearchParams()

  const statuses = useMemo(
    () =>
      (params.get('status') ?? '')
        .split(',')
        .filter((value): value is PlanStatus => VALID.has(value as PlanStatus)),
    [params],
  )
  const query = params.get('q') ?? ''
  const archived = params.get('archived') === 'true'
  const source = params.get('source') ?? ''

  const setSource = useCallback(
    (next: string) => {
      setParams(
        (current) => {
          const updated = new URLSearchParams(current)
          if (next) updated.set('source', next)
          else updated.delete('source')
          return updated
        },
        { replace: true },
      )
    },
    [setParams],
  )

  const setStatuses = useCallback(
    (next: PlanStatus[]) => {
      setParams(
        (current) => {
          const updated = new URLSearchParams(current)
          if (next.length) updated.set('status', next.join(','))
          else updated.delete('status')
          return updated
        },
        { replace: true },
      )
    },
    [setParams],
  )

  const setQuery = useCallback(
    (next: string) => {
      setParams(
        (current) => {
          const updated = new URLSearchParams(current)
          if (next) updated.set('q', next)
          else updated.delete('q')
          return updated
        },
        { replace: true },
      )
    },
    [setParams],
  )

  const toggleStatus = useCallback(
    (status: PlanStatus) => {
      setStatuses(
        statuses.includes(status)
          ? statuses.filter((value) => value !== status)
          : [...statuses, status],
      )
    },
    [statuses, setStatuses],
  )

  return { statuses, query, archived, source, setStatuses, setQuery, setSource, toggleStatus }
}

export const ARCHIVED_HREF = '/plans?archived=true'

/** The source survives every other navigation: it scopes the queue, it is not a filter within it. */
export function planListHref(statuses: PlanStatus[], source = ''): string {
  const params = new URLSearchParams()
  if (statuses.length) params.set('status', statuses.join(','))
  if (source) params.set('source', source)

  const query = params.toString()
  return query ? `/plans?${query}` : '/plans'
}

export function archivedHref(source = ''): string {
  return source ? `${ARCHIVED_HREF}&source=${source}` : ARCHIVED_HREF
}
