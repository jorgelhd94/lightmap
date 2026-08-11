import { describe, expect, it } from 'vitest'

import { archivedHref, planListHref } from '@/hooks/usePlanFilters'

// The project scopes the queue, it is not a filter within it, so it survives every other
// navigation — a status link that dropped it would silently widen what the screen is showing.
describe('the links the navigation builds', () => {
  it('carries the project through a status filter', () => {
    expect(planListHref(['in_review'], 'prj-1')).toBe('/plans?status=in_review&project=prj-1')
    expect(archivedHref('prj-1')).toBe('/plans?archived=true&project=prj-1')
  })

  it('joins several statuses into one link', () => {
    expect(planListHref(['in_review', 'changes_requested'], 'prj-1')).toBe(
      '/plans?status=in_review%2Cchanges_requested&project=prj-1',
    )
  })

  it('leaves the query out entirely when there is nothing to say', () => {
    expect(planListHref([], '')).toBe('/plans')
    expect(archivedHref('')).toBe('/plans?archived=true')
  })
})
