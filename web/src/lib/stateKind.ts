import { CircleCheck, CircleDot, CircleX, Hourglass, Play, type LucideIcon } from 'lucide-react'

import type { StateKind } from '@/api/types'

/**
 * What a reader needs from a state before its name: whether the thing is still moving, waiting on
 * somebody else, or finished. Per-kind presentation lives here and nowhere else.
 */
export interface StateMeta {
  label: string
  icon: LucideIcon
  accent: string
  ring: string
}

export const STATE_META: Record<StateKind, StateMeta> = {
  initial: { label: 'Start', icon: Play, accent: 'text-ink-2', ring: 'border-line-strong' },
  active: { label: 'Active', icon: CircleDot, accent: 'text-brand-hi', ring: 'border-brand/50' },
  waiting: { label: 'Waiting', icon: Hourglass, accent: 'text-flow', ring: 'border-flow/50' },
  success: { label: 'Done', icon: CircleCheck, accent: 'text-success', ring: 'border-success/50' },
  failure: { label: 'Failed', icon: CircleX, accent: 'text-danger', ring: 'border-danger/50' },
}
