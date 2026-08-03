import { ApiError } from '@/api/client'
import type { PlanBlock } from '@/api/types'
import { CalloutForm } from '@/components/blocks/editor/forms/CalloutForm'
import { NoteForm } from '@/components/blocks/editor/forms/NoteForm'
import { OpenQuestionForm } from '@/components/blocks/editor/forms/OpenQuestionForm'
import { RiskForm } from '@/components/blocks/editor/forms/RiskForm'
import { PayloadEditor } from '@/components/blocks/editor/PayloadEditor'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ACCENT, BLOCK_META } from '@/lib/blockMeta'
import { cn } from '@/lib/utils'

interface BlockEditorDialogProps {
  block: PlanBlock | null
  pending: boolean
  error: unknown
  onSave: (blockId: string, payload: unknown) => void
  onClose: () => void
}

export function BlockEditorDialog({
  block,
  pending,
  error,
  onSave,
  onClose,
}: BlockEditorDialogProps) {
  if (!block) return null

  const meta = BLOCK_META[block.type]
  const accent = ACCENT[meta.accent]

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="flex h-[85vh] flex-col gap-4 overflow-hidden border-line bg-surface sm:max-w-2xl">
        <DialogHeader className="shrink-0 space-y-1 pr-6">
          <DialogTitle className="flex items-center gap-2 text-sm">
            <span
              className={cn(
                'grid size-5 shrink-0 place-items-center rounded-md border',
                accent.border,
                accent.bg,
                accent.text,
              )}
              aria-hidden
            >
              <meta.icon className="size-3" />
            </span>
            Edit {meta.label.toLowerCase()}
            <span className="font-mono text-2xs font-normal text-ink-3">{block.id}</span>
          </DialogTitle>
          <DialogDescription className="text-xs">
            The server validates this against the same schema the agent writes through. A bad shape
            comes back as a field error instead of reaching the plan.
          </DialogDescription>
        </DialogHeader>

        <BlockPayloadEditor
          block={block}
          pending={pending}
          onSave={(payload) => onSave(block.id, payload)}
          onCancel={onClose}
        />

        <ServerErrors error={error} />
      </DialogContent>
    </Dialog>
  )
}

interface BlockPayloadEditorProps {
  block: PlanBlock
  pending: boolean
  onSave: (payload: unknown) => void
  onCancel: () => void
}

// Switching on the block type is what keeps each form typed to its own payload:
// inside every arm `block.payload` is narrowed, so no cast is needed anywhere.
function BlockPayloadEditor({ block, pending, onSave, onCancel }: BlockPayloadEditorProps) {
  const shared = { pending, onSave, onCancel }

  switch (block.type) {
    case 'note':
      return <PayloadEditor initial={block.payload} Form={NoteForm} {...shared} />
    case 'risk':
      return <PayloadEditor initial={block.payload} Form={RiskForm} {...shared} />
    case 'callout':
      return <PayloadEditor initial={block.payload} Form={CalloutForm} {...shared} />
    case 'open_question':
      return <PayloadEditor initial={block.payload} Form={OpenQuestionForm} {...shared} />
    default:
      return <PayloadEditor initial={block.payload} {...shared} />
  }
}

function ServerErrors({ error }: { error: unknown }) {
  if (!error) return null

  const fields = error instanceof ApiError ? error.fields : []
  const message = error instanceof Error ? error.message : 'Could not save this block'

  return (
    <div
      role="alert"
      className="shrink-0 rounded-lg border border-danger/30 bg-danger-soft px-3 py-2 text-xs"
    >
      <p className="font-medium text-danger">{message}</p>
      {fields.length > 0 && (
        <ul className="mt-1 space-y-0.5 text-ink-2">
          {fields.map((field) => (
            <li key={field.field}>
              <span className="font-mono text-danger">{field.field}</span> — {field.message}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
