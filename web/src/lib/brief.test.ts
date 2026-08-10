import { describe, expect, it } from 'vitest'

import { briefIsEmpty, planBrief } from '@/lib/brief'
import { block, everyBlockType } from '@/test/fixtures'

describe('the brief above the document', () => {
  const brief = planBrief(everyBlockType())

  it('names the direction the agent committed to', () => {
    expect(planBrief([block('callout', { tone: 'decision', title: 'Congelar mueve el dinero', text: 'x' })]).decisions)
      .toEqual(['Congelar mueve el dinero'])
  })

  it('falls back to the text when a callout carries no title', () => {
    expect(planBrief([block('callout', { tone: 'decision', text: 'La direccion' })]).decisions)
      .toEqual(['La direccion'])
  })

  it('counts questions, not the blocks holding them', () => {
    expect(brief.questions).toBe(2)
  })

  it('splits the files by what happens to each, and ignores directories', () => {
    expect(brief.files).toEqual({ added: 1, modified: 1, deleted: 1, total: 3 })
  })

  it('counts the endpoints and the tables', () => {
    expect(brief.endpoints).toEqual(['POST /api/v1/frozen-amounts'])
    expect(brief.models).toEqual(['account_frozen_amounts'])
  })

  it('times only the prose, because that is what has to be read', () => {
    const wall = planBrief([block('note', { text: 'palabra '.repeat(440) })])
    expect(wall.readingMinutes).toBe(2)
    // Never zero: a plan someone opened always costs at least a minute of attention.
    expect(planBrief([block('note', { text: 'Corto' })]).readingMinutes).toBe(1)
  })

  it('says there is nothing worth showing when there is not', () => {
    expect(briefIsEmpty(planBrief([block('note', { text: 'Solo prosa' })]))).toBe(true)
    expect(briefIsEmpty(brief)).toBe(false)
  })
})
