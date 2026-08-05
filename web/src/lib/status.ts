import {
  CheckCheck,
  CircleCheck,
  CircleSlash,
  Eye,
  MessageSquareWarning,
  PencilLine,
  ShieldAlert,
  ShieldCheck,
  ShieldQuestion,
  type LucideIcon,
} from 'lucide-react'

import type { PlanStatus, Risk } from '@/api/types'

export interface StatusMeta {
  label: string
  icon: LucideIcon
  /** Solid colour for dots and bars. */
  dot: string
  /** Border + tinted background + text, for badges. */
  chip: string
  /** Foreground only, for counters and inline emphasis. */
  text: string
}

export const STATUS_META: Record<PlanStatus, StatusMeta> = {
  draft: {
    label: 'Draft',
    icon: PencilLine,
    dot: 'bg-ink-3',
    chip: 'border-line bg-sunken text-ink-2',
    text: 'text-ink-3',
  },
  in_review: {
    label: 'In review',
    icon: Eye,
    dot: 'bg-brand',
    chip: 'border-brand/35 bg-brand-soft text-brand-hi',
    text: 'text-brand-hi',
  },
  changes_requested: {
    label: 'Changes requested',
    icon: MessageSquareWarning,
    dot: 'bg-question',
    chip: 'border-question/35 bg-question-soft text-question',
    text: 'text-question',
  },
  approved: {
    label: 'Approved',
    icon: CircleCheck,
    dot: 'bg-success',
    chip: 'border-success/35 bg-success-soft text-success',
    text: 'text-success',
  },
  done: {
    label: 'Done',
    icon: CheckCheck,
    dot: 'bg-ink-3',
    chip: 'border-line bg-raised text-ink-2',
    text: 'text-ink-2',
  },
  rejected: {
    label: 'Rejected',
    icon: CircleSlash,
    dot: 'bg-danger',
    chip: 'border-danger/35 bg-danger-soft text-danger',
    text: 'text-danger',
  },
}

/** Reading order of the review queue: what needs a human first comes first. */
export const STATUS_ORDER: PlanStatus[] = [
  'in_review',
  'changes_requested',
  'draft',
  'approved',
  'done',
  'rejected',
]

/** A plan in one of these is waiting on a person, not on the agent. */
export const NEEDS_REVIEW: PlanStatus[] = ['in_review', 'changes_requested']

export interface RiskMeta {
  label: string
  short: string
  icon: LucideIcon
  bar: string
  chip: string
  text: string
  /** The rail down the side of the block and the panel behind it, as a callout wears them. */
  rail: string
  panel: string
}

export const RISK_META: Record<Risk, RiskMeta> = {
  low: {
    label: 'Low risk',
    short: 'Low',
    icon: ShieldCheck,
    bar: 'bg-line-strong',
    chip: 'border-line bg-sunken text-ink-3',
    text: 'text-ink-3',
    rail: 'border-l-line-strong',
    panel: 'bg-sunken',
  },
  med: {
    label: 'Medium risk',
    short: 'Med',
    icon: ShieldQuestion,
    bar: 'bg-question',
    chip: 'border-question/35 bg-question-soft text-question',
    text: 'text-question',
    rail: 'border-l-question',
    panel: 'bg-question-soft',
  },
  high: {
    label: 'High risk',
    short: 'High',
    icon: ShieldAlert,
    bar: 'bg-danger',
    chip: 'border-danger/35 bg-danger-soft text-danger',
    text: 'text-danger',
    rail: 'border-l-danger',
    panel: 'bg-danger-soft',
  },
}

export const RISK_RANK: Record<Risk, number> = { low: 0, med: 1, high: 2 }
