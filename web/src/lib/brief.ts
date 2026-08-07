import type { CalloutTone, PlanBlock } from '@/api/types'

/** What the reviewer is being asked to approve, derived from the blocks the agent wrote. */
export interface PlanBrief {
  /** The directions the agent committed to; a `decision` callout is where it states one. */
  decisions: string[]
  /** Callouts that say something could go wrong, loudest first. */
  alerts: { tone: CalloutTone; text: string }[]
  questions: number
  files: { added: number; modified: number; deleted: number; total: number }
  endpoints: string[]
  models: string[]
  /** Words of prose only: what the reviewer actually has to read, at 220 wpm. */
  readingMinutes: number
}

const ALERT_TONES: CalloutTone[] = ['danger', 'warning']

/**
 * The plan compressed to what a reviewer needs before deciding whether to trust it. Derived on
 * every read like `Plan.Outline()`, never stored: a stored summary is free to disagree with the
 * document, and this one exists precisely because the document is too long to hold in your head.
 */
export function planBrief(blocks: PlanBlock[]): PlanBrief {
  const brief: PlanBrief = {
    decisions: [],
    alerts: [],
    questions: 0,
    files: { added: 0, modified: 0, deleted: 0, total: 0 },
    endpoints: [],
    models: [],
    readingMinutes: 0,
  }
  let words = 0

  for (const block of blocks) {
    switch (block.type) {
      case 'callout': {
        const title = block.payload.title?.trim()
        if (block.payload.tone === 'decision') brief.decisions.push(title || block.payload.text)
        if (ALERT_TONES.includes(block.payload.tone)) {
          brief.alerts.push({ tone: block.payload.tone, text: title || block.payload.text })
        }
        words += count(block.payload.text)
        break
      }
      case 'open_question':
        brief.questions += block.payload.questions.length
        break
      case 'file_tree':
        for (const entry of block.payload.entries) {
          if (entry.kind === 'dir') continue
          brief.files.total += 1
          if (entry.change === 'add') brief.files.added += 1
          if (entry.change === 'modify') brief.files.modified += 1
          if (entry.change === 'delete') brief.files.deleted += 1
        }
        break
      case 'api_contract':
        brief.endpoints.push(`${block.payload.method} ${block.payload.route}`)
        break
      case 'data_model':
        brief.models.push(block.payload.name)
        break
      case 'note':
      case 'quote':
      case 'list_item':
        words += count(block.payload.text)
        break
    }
  }

  // Danger before warning, so the first alert shown is the one that matters most.
  brief.alerts.sort((a, b) => ALERT_TONES.indexOf(a.tone) - ALERT_TONES.indexOf(b.tone))
  brief.readingMinutes = Math.max(1, Math.round(words / 220))
  return brief
}

const count = (text: string) => text.split(/\s+/).filter(Boolean).length

/** True when there is nothing worth putting above the document. */
export function briefIsEmpty(brief: PlanBrief): boolean {
  return (
    brief.decisions.length === 0 &&
    brief.alerts.length === 0 &&
    brief.questions === 0 &&
    brief.files.total === 0 &&
    brief.endpoints.length === 0 &&
    brief.models.length === 0
  )
}
