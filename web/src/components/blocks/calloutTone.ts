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
  rail: string
  accent: string
}

export const CALLOUT_TONES: Record<CalloutTone, CalloutToneMeta> = {
  info: { icon: Info, rail: 'border-brand/30 bg-brand-soft/50', accent: 'text-brand-hi' },
  decision: { icon: Lightbulb, rail: 'border-flow/30 bg-flow-soft/50', accent: 'text-flow' },
  warning: {
    icon: TriangleAlert,
    rail: 'border-question/30 bg-question-soft/50',
    accent: 'text-question',
  },
  danger: { icon: OctagonAlert, rail: 'border-danger/30 bg-danger-soft/50', accent: 'text-danger' },
  success: {
    icon: CircleCheck,
    rail: 'border-success/30 bg-success-soft/50',
    accent: 'text-success',
  },
}
