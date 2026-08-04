import {
  CircleCheck,
  Info,
  Lightbulb,
  OctagonAlert,
  TriangleAlert,
  type LucideIcon,
} from 'lucide-react'

import type { CalloutTone } from '@/api/types'

export interface CalloutToneMeta {
  icon: LucideIcon
  /** Notion tints the whole callout; the left rail belongs to a quote. */
  fill: string
  accent: string
}

export const CALLOUT_TONES: Record<CalloutTone, CalloutToneMeta> = {
  info: { icon: Info, fill: 'border-brand/30 bg-brand-soft/60', accent: 'text-brand-hi' },
  decision: { icon: Lightbulb, fill: 'border-flow/30 bg-flow-soft/60', accent: 'text-flow' },
  warning: {
    icon: TriangleAlert,
    fill: 'border-question/30 bg-question-soft/60',
    accent: 'text-question',
  },
  danger: { icon: OctagonAlert, fill: 'border-danger/30 bg-danger-soft/60', accent: 'text-danger' },
  success: {
    icon: CircleCheck,
    fill: 'border-success/30 bg-success-soft/60',
    accent: 'text-success',
  },
}
