import type { PlanBlock } from '@/api/types'
import { ApiContractBlock } from '@/components/blocks/ApiContractBlock'
import { CalloutBlock } from '@/components/blocks/CalloutBlock'
import { CodeBlock } from '@/components/blocks/CodeBlock'
import { DataModelBlock } from '@/components/blocks/DataModelBlock'
import { DiagramBlock } from '@/components/blocks/DiagramBlock'
import { DiffBlock } from '@/components/blocks/DiffBlock'
import { FileMapBlock } from '@/components/blocks/FileMapBlock'
import { FileTreeBlock } from '@/components/blocks/FileTreeBlock'
import { FlowRefBlock } from '@/components/blocks/FlowRefBlock'
import { HeadingBlock } from '@/components/blocks/HeadingBlock'
import { NoteBlock } from '@/components/blocks/NoteBlock'
import { OpenQuestionBlock } from '@/components/blocks/OpenQuestionBlock'
import { RiskBlock } from '@/components/blocks/RiskBlock'

interface BlockBodyProps {
  block: PlanBlock
  canAnswer: boolean
  pending: boolean
  onAnswer?: (blockId: string, answer: string) => void
}

/** One renderer per block type, dispatched here and nowhere else. */
export function BlockBody({ block, canAnswer, pending, onAnswer }: BlockBodyProps) {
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
      return <RiskBlock payload={block.payload} blockId={block.id} />
    case 'note':
      return <NoteBlock payload={block.payload} blockId={block.id} />
    case 'heading':
      return <HeadingBlock payload={block.payload} blockId={block.id} />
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
      return <CalloutBlock payload={block.payload} blockId={block.id} />
    default:
      return assertNever(block)
  }
}

function assertNever(block: never): never {
  throw new Error(`unhandled block type: ${JSON.stringify(block)}`)
}
