import {
  CheckCheck,
  CircleCheck,
  CircleSlash,
  Eye,
  MessageSquareWarning,
  PencilLine,
  SendHorizontal,
  type LucideIcon,
} from 'lucide-react'

import type { Decision, PlanStatus } from '@/api/types'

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

/** Publishing is not a decision — it is a separate endpoint — but it sits in the same control. */
export type ReviewAction = 'publish' | Decision

export interface ReviewActionMeta {
  label: string
  icon: LucideIcon
  /** Filled style, for when this action is the primary one. */
  solid: string
  /** Set when the transition cannot be walked back, so the control asks first. */
  confirm?: { title: string; body: string; action: string }
}

export const REVIEW_ACTION_META: Record<ReviewAction, ReviewActionMeta> = {
  publish: {
    label: 'Publish for review',
    icon: SendHorizontal,
    solid: 'bg-brand text-white hover:bg-brand/90',
  },
  approve: {
    label: 'Approve',
    icon: CircleCheck,
    solid: 'bg-success text-white hover:bg-success/90',
  },
  request_changes: {
    label: 'Request changes',
    icon: MessageSquareWarning,
    solid: 'bg-question text-white hover:bg-question/90',
  },
  done: {
    label: 'Mark done',
    icon: CheckCheck,
    solid: 'bg-raised text-ink hover:bg-overlay',
  },
  reject: {
    label: 'Reject',
    icon: CircleSlash,
    solid: 'bg-danger text-white hover:bg-danger/90',
    confirm: {
      title: 'Reject this plan?',
      body: 'Rejected is a terminal status: the plan cannot be reopened, edited or approved afterwards. Request changes instead if the agent should have another go.',
      action: 'Reject the plan',
    },
  },
}

/** Which action gets the primary button when more than one is offered. Terminal ones go last. */
export const REVIEW_ACTION_ORDER: ReviewAction[] = [
  'publish',
  'approve',
  'done',
  'request_changes',
  'reject',
]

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

