import { describe, expect, it } from 'vitest'

import { toProseMirror, toWire } from '@/editor/document'
import { everyBlockType, block, planWith } from '@/test/fixtures'

/** What comes off the wire and straight back onto it, which is what opening a plan does. */
const roundTrip = (blocks = everyBlockType()) => {
  const plan = planWith(blocks)
  return { plan, body: toWire(plan, toProseMirror(plan), plan.revision) }
}

describe('the document round trip', () => {
  // Reading a plan used to be a write: ProseMirror normalises as it parses, the save fired, the
  // revision climbed, and a plan written under an older budget could not be opened at all.
  it('gives back exactly what it was given, for every block type', () => {
    const { plan, body } = roundTrip()
    expect(body.blocks).toEqual(
      plan.blocks.map((b) => ({ id: b.id, type: b.type, payload: b.payload })),
    )
  })

  it('carries a block type it has no renderer for through untouched', () => {
    const exotic = { id: 'b-x', type: 'gantt', payload: { rows: [1, 2], nested: { a: true } } }
    const plan = planWith([exotic as never])
    const { blocks } = toWire(plan, toProseMirror(plan), plan.revision)
    expect(blocks).toEqual([{ id: 'b-x', type: 'gantt', payload: exotic.payload }])
  })

  it('claims the revision the document was built from, not a newer one', () => {
    const { body } = roundTrip()
    expect(body.revision).toBe(7)
  })
})

describe('fields Go drops on the way out', () => {
  // omitempty means the server never sends these back, so sending them makes an untouched
  // document look edited and turns every open into a save.
  it('omits a list item that is neither checked nor indented', () => {
    const { body } = roundTrip([block('list_item', { marker: 'bullet', text: 'Sin adornos' })])
    expect(body.blocks.map((b) => b.payload)).toEqual([{ marker: 'bullet', text: 'Sin adornos' }])
  })

  it('omits a callout title that is not there', () => {
    const { body } = roundTrip([block('callout', { tone: 'info', text: 'Sin titulo' })])
    expect(body.blocks.map((b) => b.payload)).toEqual([{ tone: 'info', text: 'Sin titulo' }])
  })

  it('keeps checked, and an indent that has something to hang off', () => {
    const { body } = roundTrip([
      block('list_item', { marker: 'todo', text: 'Padre' }),
      block('list_item', { marker: 'todo', text: 'Hecho', checked: true, indent: 1 }),
    ])
    expect(body.blocks.map((b) => b.payload)).toEqual([
      { marker: 'todo', text: 'Padre' },
      { marker: 'todo', text: 'Hecho', checked: true, indent: 1 },
    ])
  })

  // An indent with no parent above it is not a list, so it is flattened rather than propped up
  // with an empty level — see `buildable` in lists.ts.
  it('flattens an indent that starts out of nowhere', () => {
    const { body } = roundTrip([block('list_item', { marker: 'bullet', text: 'Sin padre', indent: 3 })])
    expect(body.blocks.map((b) => b.payload)).toEqual([{ marker: 'bullet', text: 'Sin padre' }])
  })
})

describe('what does not become a block', () => {
  it('drops a paragraph the reviewer emptied', () => {
    const plan = planWith([block('note', { text: 'Se queda' })])
    const doc = toProseMirror(plan)
    doc.content?.push({ type: 'paragraph', content: [] })

    const { blocks } = toWire(plan, doc, plan.revision)
    expect(blocks).toHaveLength(1)
  })

  // Enter splits a block and both halves briefly wear the same id; the second must arrive as new
  // or the save would rewrite the first one with the second one's text.
  it('sends the second half of a split block without an id', () => {
    const plan = planWith([block('note', { text: 'Original' })])
    const doc = toProseMirror(plan)
    const [original] = doc.content ?? []
    doc.content?.push({ ...original, content: [{ type: 'text', text: 'La otra mitad' }] })

    const { blocks } = toWire(plan, doc, plan.revision)
    expect(blocks).toHaveLength(2)
    expect(blocks[0]?.id).toBe(plan.blocks[0]?.id)
    expect(blocks[1]?.id).toBe('')
  })
})
