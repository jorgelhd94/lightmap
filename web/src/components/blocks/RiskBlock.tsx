import type { RiskPayload } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'
import { EditableProse } from '@/components/plan/edit/EditableProse'
import { usePlanEditing } from '@/components/plan/edit/PlanEditingProvider'
import { RISK_META } from '@/lib/status'
import { cn } from '@/lib/utils'

export function RiskBlock({ payload, blockId }: { payload: RiskPayload; blockId: string }) {
  const meta = RISK_META[payload.level]
  const editing = usePlanEditing()

  return (
    <div className="flex gap-3 rounded-r-md border-l-2 border-danger bg-danger-soft/30 py-2.5 pl-4 pr-4">
      <meta.icon className={cn('mt-0.5 size-4 shrink-0', meta.text)} aria-hidden />
      <div className="min-w-0 flex-1 space-y-1">
        <p className={cn('text-2xs font-medium uppercase tracking-wider', meta.text)}>
          {meta.label}
        </p>
        <EditableProse
          value={payload.text}
          editable={editing.enabled}
          placeholder="Describe the risk"
          inputClassName="text-sm leading-relaxed text-ink-2"
          onSave={(text) => editing.patchBlock(blockId, { ...payload, text })}
        >
          <Markdown className="text-sm text-ink-2">{payload.text}</Markdown>
        </EditableProse>
      </div>
    </div>
  )
}
