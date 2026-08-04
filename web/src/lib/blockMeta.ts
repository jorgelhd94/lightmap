import {
  CircleHelp,
  Code,
  Database,
  FileDiff,
  FileStack,
  FolderTree,
  Heading2,
  Megaphone,
  StickyNote,
  TriangleAlert,
  Waypoints,
  Webhook,
  Workflow,
  type LucideIcon,
} from 'lucide-react'

import type { BlockType } from '@/api/types'

export type Accent = 'neutral' | 'question' | 'danger' | 'flow' | 'contract' | 'brand'

export interface AccentClasses {
  text: string
  border: string
  bg: string
  ring: string
}

export const ACCENT: Record<Accent, AccentClasses> = {
  neutral: {
    text: 'text-ink-3',
    border: 'border-line',
    bg: 'bg-raised',
    ring: 'ring-line-strong',
  },
  brand: {
    text: 'text-brand-hi',
    border: 'border-brand/30',
    bg: 'bg-brand-soft',
    ring: 'ring-brand/40',
  },
  question: {
    text: 'text-question',
    border: 'border-question/30',
    bg: 'bg-question-soft',
    ring: 'ring-question/40',
  },
  danger: {
    text: 'text-danger',
    border: 'border-danger/30',
    bg: 'bg-danger-soft',
    ring: 'ring-danger/40',
  },
  flow: {
    text: 'text-flow',
    border: 'border-flow/30',
    bg: 'bg-flow-soft',
    ring: 'ring-flow/40',
  },
  contract: {
    text: 'text-contract',
    border: 'border-contract/30',
    bg: 'bg-contract-soft',
    ring: 'ring-contract/40',
  },
}

export interface BlockMeta {
  label: string
  icon: LucideIcon
  accent: Accent
}

export const BLOCK_META: Record<BlockType, BlockMeta> = {
  open_question: { label: 'Open question', icon: CircleHelp, accent: 'question' },
  heading: { label: 'Heading', icon: Heading2, accent: 'neutral' },
  callout: { label: 'Callout', icon: Megaphone, accent: 'brand' },
  risk: { label: 'Risk', icon: TriangleAlert, accent: 'danger' },
  diagram: { label: 'Diagram', icon: Workflow, accent: 'flow' },
  api_contract: { label: 'Endpoint', icon: Webhook, accent: 'contract' },
  data_model: { label: 'Data model', icon: Database, accent: 'contract' },
  code: { label: 'Code', icon: Code, accent: 'neutral' },
  diff: { label: 'Diff', icon: FileDiff, accent: 'neutral' },
  file_tree: { label: 'File tree', icon: FolderTree, accent: 'neutral' },
  file_map: { label: 'Files touched', icon: FileStack, accent: 'neutral' },
  flow_ref: { label: 'Flow', icon: Waypoints, accent: 'flow' },
  note: { label: 'Note', icon: StickyNote, accent: 'neutral' },
}
