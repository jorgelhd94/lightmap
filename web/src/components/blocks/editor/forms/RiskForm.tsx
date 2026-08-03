import type { Risk, RiskPayload } from '@/api/types'
import { FieldRow } from '@/components/blocks/editor/forms/FieldRow'
import type { BlockFormProps } from '@/components/blocks/editor/forms/types'
import { Textarea } from '@/components/ui/textarea'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { RISK_META } from '@/lib/status'

const LEVELS: Risk[] = ['low', 'med', 'high']

export function RiskForm({ value, onChange }: BlockFormProps<RiskPayload>) {
  return (
    <div className="space-y-4">
      <FieldRow label="Level">
        <ToggleGroup
          type="single"
          value={value.level}
          onValueChange={(next) => next && onChange({ ...value, level: next as Risk })}
          className="justify-start"
        >
          {LEVELS.map((level) => {
            const meta = RISK_META[level]
            return (
              <ToggleGroupItem key={level} value={level} className="gap-1.5 px-3 text-xs">
                <meta.icon className="size-3.5" aria-hidden />
                {meta.label}
              </ToggleGroupItem>
            )
          })}
        </ToggleGroup>
      </FieldRow>

      <FieldRow label="What could go wrong" htmlFor="risk-text" hint="Markdown is rendered.">
        <Textarea
          id="risk-text"
          rows={5}
          value={value.text}
          onChange={(event) => onChange({ ...value, text: event.target.value })}
          className="resize-y bg-sunken text-sm"
        />
      </FieldRow>
    </div>
  )
}
