import type { CalloutPayload, CalloutTone } from '@/api/types'
import { FieldRow } from '@/components/blocks/editor/forms/FieldRow'
import type { BlockFormProps } from '@/components/blocks/editor/forms/types'
import { CALLOUT_TONES } from '@/components/blocks/calloutTone'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

const TONES = Object.keys(CALLOUT_TONES) as CalloutTone[]

export function CalloutForm({ value, onChange }: BlockFormProps<CalloutPayload>) {
  return (
    <div className="space-y-4">
      <FieldRow label="Tone">
        <ToggleGroup
          type="single"
          value={value.tone}
          onValueChange={(next) => next && onChange({ ...value, tone: next as CalloutTone })}
          className="flex-wrap justify-start"
        >
          {TONES.map((tone) => {
            const meta = CALLOUT_TONES[tone]
            return (
              <ToggleGroupItem key={tone} value={tone} className="gap-1.5 px-3 text-xs capitalize">
                <meta.icon className="size-3.5" aria-hidden />
                {tone}
              </ToggleGroupItem>
            )
          })}
        </ToggleGroup>
      </FieldRow>

      <FieldRow label="Title" htmlFor="callout-title" hint="Optional.">
        <Input
          id="callout-title"
          value={value.title ?? ''}
          onChange={(event) => onChange({ ...value, title: event.target.value })}
          className="bg-sunken"
        />
      </FieldRow>

      <FieldRow label="Text" htmlFor="callout-text" hint="Markdown is rendered.">
        <Textarea
          id="callout-text"
          rows={5}
          value={value.text}
          onChange={(event) => onChange({ ...value, text: event.target.value })}
          className="resize-y bg-sunken text-sm"
        />
      </FieldRow>
    </div>
  )
}
