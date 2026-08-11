import {
  ArrowRightToLine,
  CircleCheck,
  Database,
  GitBranch,
  Globe,
  Layers,
  ListChecks,
  ShieldCheck,
  Undo2,
  type LucideIcon,
} from 'lucide-react'

import type { FlowNodeKind } from '@/api/types'

/**
 * What each kind of crossing looks like. Per-kind presentation lives here and nowhere else, the
 * same rule status and callout tones follow — a new kind gets an entry, never a colour decided
 * inside a component.
 */
export interface KindMeta {
  label: string
  icon: LucideIcon
  /** The rail down the left of the card, and the icon's colour. */
  accent: string
  tint: string
}

export const KIND_META: Record<FlowNodeKind, KindMeta> = {
  entry: { label: 'Entry', icon: ArrowRightToLine, accent: 'text-brand-hi', tint: 'bg-brand' },
  guard: { label: 'Guard', icon: ShieldCheck, accent: 'text-success', tint: 'bg-success' },
  step: { label: 'Step', icon: ListChecks, accent: 'text-ink-2', tint: 'bg-line-strong' },
  decision: { label: 'Decision', icon: GitBranch, accent: 'text-question', tint: 'bg-question' },
  write: { label: 'Write', icon: Database, accent: 'text-contract', tint: 'bg-contract' },
  enqueue: { label: 'Queued', icon: Layers, accent: 'text-flow', tint: 'bg-flow' },
  external: { label: 'External', icon: Globe, accent: 'text-danger', tint: 'bg-danger' },
  callback: { label: 'Callback', icon: Undo2, accent: 'text-flow', tint: 'bg-flow' },
  exit: { label: 'Exit', icon: CircleCheck, accent: 'text-ink-2', tint: 'bg-line-strong' },
}

export const KIND_ORDER: FlowNodeKind[] = [
  'entry',
  'guard',
  'step',
  'decision',
  'write',
  'enqueue',
  'external',
  'callback',
  'exit',
]
