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

  return { statuses, query, archived, setStatuses, setQuery, toggleStatus }
}

export const ARCHIVED_HREF = '/plans?archived=true'

export function planListHref(statuses: PlanStatus[]): string {
  return statuses.length ? `/plans?status=${statuses.join(',')}` : '/plans'
}
