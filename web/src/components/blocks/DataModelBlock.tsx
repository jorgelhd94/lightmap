import { ArrowRight, KeyRound, Link2 } from 'lucide-react'

import type { DataModelField, DataModelPayload } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'

export function DataModelBlock({ payload }: { payload: DataModelPayload }) {
  return (
    <div className="space-y-3">
      <div className="overflow-hidden rounded-lg border border-line bg-sunken">
        <table className="w-full border-collapse text-left">
          <thead>
            <tr className="text-2xs uppercase tracking-wider text-ink-3">
              <th className="py-1.5 pl-3 pr-2 font-medium">Field</th>
              <th className="py-1.5 pr-2 font-medium">Type</th>
              <th className="py-1.5 pr-3 font-medium">Notes</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line border-t border-line">
            {payload.fields.map((field) => (
              <FieldRow key={field.name} field={field} />
            ))}
          </tbody>
        </table>
      </div>

      {payload.relations && payload.relations.length > 0 && (
        <div className="space-y-1.5">
          <p className="text-2xs font-medium uppercase tracking-wider text-ink-3">Relations</p>
          <ul className="space-y-1">
            {payload.relations.map((relation) => (
              <li
                key={`${relation.from}-${relation.to}-${relation.cardinality}`}
                className="flex flex-wrap items-center gap-2 text-xs"
              >
                <span className="font-mono text-ink">{relation.from}</span>
                <span className="inline-flex items-center gap-1 rounded border border-contract/25 bg-contract-soft px-1.5 py-0.5 font-mono text-2xs text-contract">
                  {relation.cardinality}
                  <ArrowRight className="size-2.5" aria-hidden />
                </span>
                <span className="font-mono text-ink">{relation.to}</span>
                {relation.notes && <span className="text-2xs text-ink-3">{relation.notes}</span>}
              </li>
            ))}
          </ul>
        </div>
      )}

      {payload.notes && <Markdown className="text-xs text-ink-3">{payload.notes}</Markdown>}
    </div>
  )
}

function FieldRow({ field }: { field: DataModelField }) {
  return (
    <tr>
      <td className="py-1.5 pl-3 pr-2 align-top">
        <span className="flex items-center gap-1.5">
          {field.pk ? (
            <KeyRound className="size-3 shrink-0 text-question" aria-label="primary key" />
          ) : field.fk ? (
            <Link2 className="size-3 shrink-0 text-contract" aria-label="foreign key" />
          ) : (
            <span className="size-3 shrink-0" aria-hidden />
          )}
          <span className="font-mono text-xs text-ink">{field.name}</span>
        </span>
      </td>
      <td className="py-1.5 pr-2 align-top font-mono text-xs text-ink-2">{field.type}</td>
      <td className="py-1.5 pr-3 align-top">
        <span className="flex flex-wrap items-center gap-1.5 text-2xs">
          {field.pk && (
            <span className="rounded bg-question-soft px-1.5 py-0.5 font-medium text-question">
              PK
            </span>
          )}
          {field.fk && (
            <span className="rounded bg-contract-soft px-1.5 py-0.5 font-mono text-contract">
              → {field.fk}
            </span>
          )}
          {!field.required && !field.pk && <span className="text-ink-3">nullable</span>}
          {field.notes && <span className="text-ink-3">{field.notes}</span>}
        </span>
      </td>
    </tr>
  )
}
