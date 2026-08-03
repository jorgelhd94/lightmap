import type { ReactNode } from 'react'

import type { PlanBlock } from '@/api/types'
import { ApiContractBlock } from '@/components/blocks/ApiContractBlock'
import { BlockShell } from '@/components/blocks/BlockShell'
import { CalloutBlock } from '@/components/blocks/CalloutBlock'
import { CodeBlock } from '@/components/blocks/CodeBlock'
import { DataModelBlock } from '@/components/blocks/DataModelBlock'
import { DiagramBlock } from '@/components/blocks/DiagramBlock'
import { DiagramStyleToggle } from '@/components/blocks/DiagramStyleToggle'
import { DiffBlock } from '@/components/blocks/DiffBlock'
import { FileMapBlock } from '@/components/blocks/FileMapBlock'
import { FileTreeBlock } from '@/components/blocks/FileTreeBlock'
import { FlowRefBlock } from '@/components/blocks/FlowRefBlock'
import { NoteBlock } from '@/components/blocks/NoteBlock'
import { OpenQuestionBlock } from '@/components/blocks/OpenQuestionBlock'
import { RiskBlock } from '@/components/blocks/RiskBlock'
import { CopyButton } from '@/components/common/CopyButton'
import { diffStats } from '@/lib/diff'

interface BlockRendererProps {
  block: PlanBlock
  commentCount?: number
  selected?: boolean
  canAnswer?: boolean
  pending?: boolean
  onComment?: (blockId: string) => void
  onAnswer?: (blockId: string, answer: string) => void
  onEdit?: (block: PlanBlock) => void
}

// One component per block type, dispatched exhaustively. A new block type on
// the server fails to compile here until it gets its own renderer.
export function BlockRenderer({
  block,
  commentCount = 0,
  selected = false,
  canAnswer = false,
  pending = false,
  onComment,
  onAnswer,
  onEdit,
}: BlockRendererProps) {
  // A callout is prose with a coloured rail; wrapping it in the block chrome
  // would bury the one line it exists to shout.
  if (block.type === 'callout') {
    return <CalloutBlock payload={block.payload} />
  }

  return (
    <BlockShell
      type={block.type}
      meta={headerMeta(block)}
      actions={copyable(block)}
      commentCount={commentCount}
      selected={selected}
      onComment={onComment ? () => onComment(block.id) : undefined}
      onEdit={onEdit ? () => onEdit(block) : undefined}
    >
      <BlockBody block={block} canAnswer={canAnswer} pending={pending} onAnswer={onAnswer} />
    </BlockShell>
  )
}

/** The one identifier that tells you which block this is without reading the body. */
function headerMeta(block: PlanBlock): ReactNode {
  switch (block.type) {
    case 'api_contract':
      return <span className="font-mono">{block.payload.route}</span>
    case 'code':
      return block.payload.filename ? (
        <span className="font-mono">{block.payload.filename}</span>
      ) : (
        block.payload.language
      )
    case 'diff': {
      const { added, removed } = diffStats(block.payload.patch)
      return (
        <span className="flex min-w-0 items-center gap-2">
          <span className="truncate font-mono">{block.payload.filename}</span>
          <span className="tabular shrink-0 font-mono text-2xs">
            <span className="text-success">+{added}</span>{' '}
            <span className="text-danger">−{removed}</span>
          </span>
        </span>
      )
    }
    case 'data_model':
      return <span className="font-mono">{block.payload.name}</span>
    case 'file_tree':
      return block.payload.root ? <span className="font-mono">{block.payload.root}</span> : null
    case 'flow_ref':
      return <span className="font-mono">{block.payload.entry}</span>
    default:
      return null
  }
}

function copyable(block: PlanBlock): ReactNode {
  switch (block.type) {
    case 'code':
      return <CopyButton value={block.payload.content} label="Copy snippet" />
    case 'diff':
      return <CopyButton value={block.payload.patch} label="Copy patch" />
    case 'diagram':
      return (
        <>
          <DiagramStyleToggle />
          <CopyButton value={block.payload.source} label="Copy Mermaid source" />
        </>
      )
    default:
      return null
  }
}

function BlockBody({
  block,
  canAnswer,
  pending,
  onAnswer,
}: {
  block: PlanBlock
  canAnswer: boolean
  pending: boolean
  onAnswer?: (blockId: string, answer: string) => void
}) {
  switch (block.type) {
    case 'open_question':
      return (
        <OpenQuestionBlock
          payload={block.payload}
          blockId={block.id}
          canAnswer={canAnswer}
          pending={pending}
          onAnswer={onAnswer}
        />
      )
    case 'flow_ref':
      return <FlowRefBlock payload={block.payload} />
    case 'api_contract':
      return <ApiContractBlock payload={block.payload} />
    case 'file_map':
      return <FileMapBlock payload={block.payload} />
    case 'risk':
      return <RiskBlock payload={block.payload} />
    case 'note':
      return <NoteBlock payload={block.payload} />
    case 'diagram':
      return <DiagramBlock payload={block.payload} />
    case 'code':
      return <CodeBlock payload={block.payload} />
    case 'diff':
      return <DiffBlock payload={block.payload} />
    case 'data_model':
      return <DataModelBlock payload={block.payload} />
    case 'file_tree':
      return <FileTreeBlock payload={block.payload} />
    case 'callout':
      return <CalloutBlock payload={block.payload} />
    default:
      return assertNever(block)
  }
}

function assertNever(block: never): never {
  throw new Error(`unhandled block type: ${JSON.stringify(block)}`)
}
