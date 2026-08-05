import {
  CircleCheck,
  Info,
  OctagonAlert,
  Signpost,
  TriangleAlert,
  type LucideIcon,
} from 'lucide-react'

import type { CalloutTone } from '@/api/types'

export interface ToneMeta {
  label: string
  icon: LucideIcon
  /** The rail down the side, the panel behind it, and the icon on top. */
  rail: string
  panel: string
  text: string
}

/**
 * One accent each, and none of them brand — that one is the quote's. A new tone gets an entry
 * here, never a colour decided inside a component.
 */
export const TONE_META: Record<CalloutTone, ToneMeta> = {
  info: {
    label: 'Info',
    icon: Info,
    rail: 'border-l-contract',
    panel: 'bg-contract-soft',
    text: 'text-contract',
  },
  decision: {
    label: 'Decision',
    icon: Signpost,
    rail: 'border-l-flow',
    panel: 'bg-flow-soft',
    text: 'text-flow',
  },
  warning: {
    label: 'Warning',
    icon: TriangleAlert,
    rail: 'border-l-question',
    panel: 'bg-question-soft',
    text: 'text-question',
  },
  danger: {
    label: 'Danger',
    icon: OctagonAlert,
    rail: 'border-l-danger',
    panel: 'bg-danger-soft',
    text: 'text-danger',
  },
  success: {
    label: 'Success',
    icon: CircleCheck,
    rail: 'border-l-success',
    panel: 'bg-success-soft',
    text: 'text-success',
  },
}

export const CALLOUT_TONES: CalloutTone[] = ['info', 'decision', 'warning', 'danger', 'success']
