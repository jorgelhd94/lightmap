import { ClipboardList, Waypoints, type LucideIcon } from 'lucide-react'

export type FeatureKey = 'plans' | 'flows'

export interface Feature {
  key: FeatureKey
  label: string
  /** What the feature is for, in the words the rail cannot fit. */
  hint: string
  icon: LucideIcon
  href: string
  /** The tile when you are inside it. A light accent takes dark ink; that is contrast, not taste. */
  lit: string
}

/**
 * The apps, in rail order. Per-feature presentation lives here and nowhere else, the same rule
 * status, callout tones and node kinds follow — a third feature gets an entry, never a colour
 * decided inside a component.
 */
export const FEATURES: Feature[] = [
  {
    key: 'plans',
    label: 'Plans',
    hint: 'Written by an agent, approved by you',
    icon: ClipboardList,
    href: '/plans',
    lit: 'bg-brand text-white',
  },
  {
    key: 'flows',
    label: 'Flows',
    hint: 'What the code does today',
    icon: Waypoints,
    href: '/flows',
    lit: 'bg-flow text-canvas',
  },
]

/** A lifecycle is read as one of the flows rather than as an app of its own, so it lights Flows. */
export function featureAt(pathname: string): FeatureKey | undefined {
  if (pathname.startsWith('/plans')) return 'plans'
  if (pathname.startsWith('/flows') || pathname.startsWith('/processes')) return 'flows'
  return undefined
}
