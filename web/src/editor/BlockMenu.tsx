import type { JSONContent } from '@tiptap/core'
import {
  Code,
  FileDiff,
  FolderTree,
  Heading1,
  Heading2,
  Heading3,
  Info,
  List,
  ListOrdered,
  ListTodo,
  Minus,
  Replace,
  ShieldAlert,
  TextQuote,
  Type,
  Waypoints,
  type LucideIcon,
} from 'lucide-react'

/** One entry of the insert menu: what the writer sees, and the node it puts in the document. */
export interface BlockChoice {
  label: string
  /** The markdown that produces the same block by typing, which is how the shortcut is learnt. */
  shortcut?: string
  icon: LucideIcon
  node: JSONContent
}

export interface BlockGroup {
  title: string
  choices: BlockChoice[]
}

const heading = (level: number): JSONContent => ({ type: 'heading', attrs: { level } })

const item = (container: string, type: string): JSONContent => ({
  type: container,
  content: [{ type, content: [{ type: 'paragraph' }] }],
})

/**
 * Headings are numbered by what the writer types, not by the level the domain stores: "#" is the
 * biggest heading available here because level 1 is the plan title, which lives above the rule.
 */
export const BLOCK_GROUPS: BlockGroup[] = [
  {
    title: 'Basic blocks',
    choices: [
      { label: 'Text', icon: Type, node: { type: 'paragraph' } },
      { label: 'Heading 1', shortcut: '#', icon: Heading1, node: heading(2) },
      { label: 'Heading 2', shortcut: '##', icon: Heading2, node: heading(3) },
      { label: 'Heading 3', shortcut: '###', icon: Heading3, node: heading(4) },
      { label: 'Bulleted list', shortcut: '-', icon: List, node: item('bulletList', 'listItem') },
      { label: 'Numbered list', shortcut: '1.', icon: ListOrdered, node: item('orderedList', 'listItem') },
      { label: 'To-do list', shortcut: '[]', icon: ListTodo, node: item('taskList', 'taskItem') },
      { label: 'Quote', shortcut: '>', icon: TextQuote, node: { type: 'blockquote', content: [{ type: 'paragraph' }] } },
      { label: 'Code block', shortcut: '```', icon: Code, node: { type: 'codeBlock' } },
      { label: 'Divider', shortcut: '---', icon: Minus, node: { type: 'horizontalRule' } },
    ],
  },
  {
    title: 'Plan blocks',
    choices: [
      {
        label: 'Callout',
        icon: Info,
        node: { type: 'callout', attrs: { tone: 'info' }, content: [{ type: 'paragraph' }] },
      },
      {
        label: 'Risk',
        icon: ShieldAlert,
        node: { type: 'risk', attrs: { level: 'med' }, content: [{ type: 'paragraph' }] },
      },
      { label: 'File map', icon: Replace, node: { type: 'fileMap' } },
      { label: 'File tree', icon: FolderTree, node: { type: 'fileTree' } },
      { label: 'Flow', icon: Waypoints, node: { type: 'flowRef' } },
      { label: 'Diff', icon: FileDiff, node: { type: 'diff' } },
    ],
  },
]
