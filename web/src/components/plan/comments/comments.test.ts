import { describe, expect, it } from 'vitest'

import type { PlanComment } from '@/api/types'
import { openCountsByBlock, outdatedBlocks } from '@/components/plan/comments/CommentsPanel'

const comment = (over: Partial<PlanComment>): PlanComment => ({
  id: 'c-1',
  blockId: 'b-1',
  anchor: 'block:b-1',
  authorId: 'guest',
  authorName: 'Guest',
  body: 'Un comentario',
  reply: '',
  resolved: false,
  canEdit: true,
  outdated: false,
  createdAt: '2026-08-03T10:00:00Z',
  ...over,
})

describe('what the margin shows without a thread being opened', () => {
  it('counts only the open comments, per block', () => {
    const counts = openCountsByBlock([
      comment({ id: 'c-1', blockId: 'b-1' }),
      comment({ id: 'c-2', blockId: 'b-1' }),
      comment({ id: 'c-3', blockId: 'b-2' }),
      comment({ id: 'c-4', blockId: 'b-1', resolved: true }),
    ])
    expect(counts).toEqual({ 'b-1': 2, 'b-2': 1 })
  })

  // A comment on the plan as a whole has no block to mark.
  it('ignores a comment with nothing to anchor to', () => {
    expect(openCountsByBlock([comment({ blockId: '' })])).toEqual({})
    expect(outdatedBlocks([comment({ blockId: '', outdated: true })]).size).toBe(0)
  })

  it('marks a block whose feedback went stale', () => {
    const stale = outdatedBlocks([
      comment({ id: 'c-1', blockId: 'b-1', outdated: true }),
      comment({ id: 'c-2', blockId: 'b-2' }),
    ])
    expect([...stale]).toEqual(['b-1'])
  })
})
