import { describe, expect, it } from 'vitest'

import { fromMarkdown, toMarkdown } from '@/editor/markdownInline'

const roundTrip = (text: string) => toMarkdown(fromMarkdown(text))

describe('inline marks survive a round trip', () => {
  it.each([
    ['bold', 'El saldo **no cambia** al congelar.'],
    ['italic', 'Un *matiz* que importa.'],
    ['strike', 'Esto ~~ya no~~ aplica.'],
    ['code', 'El campo `AccountTransaction.OrderLegID` es not null.'],
    ['a link', 'Ver [el ticket](https://example.invalid/CORE-1493) para el detalle.'],
    ['several at once', '**Uno**, *dos* y `tres`.'],
    ['nothing at all', 'Prosa lisa sin ningun adorno.'],
  ])('%s', (_what, text) => {
    expect(roundTrip(text)).toBe(text)
  })
})

// A save must never invent a change the reviewer did not make: every backslash added here shows up
// in the plan the agent reads back, and reads as an edit.
describe('escaping is spent only where the text would come back different', () => {
  it.each([
    ['a lone asterisk', 'Multiplica a * b sin emphasis.'],
    ['an underscore inside a word', 'La columna frozen_amount_id.'],
    ['a stray bracket', 'Un array a[0] cualquiera.'],
    ['a bare tilde', 'Aproximadamente ~30 segundos.'],
  ])('%s comes back byte for byte', (_what, text) => {
    expect(roundTrip(text)).toBe(text)
  })

  // The one thing that does not come back verbatim, and deliberately: `__x__` is bold in
  // CommonMark, so the two spellings collapse onto the one the tool descriptions ask for.
  it('normalises the second spelling of bold onto the first', () => {
    expect(roundTrip('El sufijo queda __asi__.')).toBe('El sufijo queda **asi**.')
  })
})

describe('the shape of what comes out', () => {
  it('merges adjacent runs wearing the same marks', () => {
    const split = [
      { type: 'text', text: 'una ', marks: [{ type: 'bold' }] },
      { type: 'text', text: 'sola', marks: [{ type: 'bold' }] },
    ]
    expect(toMarkdown(split)).toBe('**una sola**')
  })

  // "**bold **" is not emphasis in CommonMark, so the padding has to move outside the fence.
  it('moves trailing whitespace outside the fence', () => {
    expect(toMarkdown([{ type: 'text', text: 'negrita ', marks: [{ type: 'bold' }] }])).toBe(
      '**negrita** ',
    )
  })

  it('lets code swallow every other mark', () => {
    const span = [{ type: 'text', text: 'a*b', marks: [{ type: 'code' }, { type: 'bold' }] }]
    expect(toMarkdown(span)).toBe('`a*b`')
  })

  it('answers empty text with nothing to store', () => {
    expect(fromMarkdown('')).toBeUndefined()
    expect(toMarkdown(undefined)).toBe('')
  })
})
