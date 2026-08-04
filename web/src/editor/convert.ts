import type { BlockType } from '@/api/types'

/** The prose types all carry one text field, which is the whole reason Turn into is limited to them. */
export function convertPayload(to: BlockType, payload: unknown): unknown {
  const text = textOf(payload)
  switch (to) {
    case 'note':
      return { text }
    case 'heading':
      return { level: 2, text: text.split('\n')[0] }
    case 'callout':
      return { tone: 'info', text }
    case 'risk':
      return { level: 'med', text }
    default:
      return payload
  }
}

function textOf(payload: unknown): string {
  if (payload && typeof payload === 'object' && 'text' in payload) {
    const value = (payload as { text: unknown }).text
    if (typeof value === 'string' && value.trim()) return value
  }
  return '…'
}
