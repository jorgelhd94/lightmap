import {
  ArrowUpDown,
  FilePen,
  Plus,
  Replace,
  SquarePen,
  Trash2,
  type LucideIcon,
} from 'lucide-react'

import type { ChangeKind } from '@/api/types'

export interface ChangeMeta {
  label: string
  icon: LucideIcon
  /** Foreground for the icon and the verb. */
  text: string
}

export const CHANGE_META: Record<ChangeKind, ChangeMeta> = {
  plan_edited: { label: 'Rewrote', icon: FilePen, text: 'text-brand-hi' },
  block_added: { label: 'Added', icon: Plus, text: 'text-success' },
  block_edited: { label: 'Edited', icon: SquarePen, text: 'text-question' },
  block_removed: { label: 'Removed', icon: Trash2, text: 'text-danger' },
  block_reordered: { label: 'Moved', icon: ArrowUpDown, text: 'text-ink-2' },
  block_retyped: { label: 'Changed the type of', icon: Replace, text: 'text-question' },
}

/** Loudest first: what was added or dropped outranks what merely moved. */
export const CHANGE_ORDER: ChangeKind[] = [
  'block_removed',
  'block_added',
  'block_retyped',
  'block_edited',
  'plan_edited',
  'block_reordered',
]
