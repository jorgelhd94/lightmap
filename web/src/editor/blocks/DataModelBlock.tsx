import { ChevronDown, ChevronRight, Database, KeyRound, Link2 } from 'lucide-react'
import { useState } from 'react'

import type { DataModelField, DataModelPayload } from '@/api/types'
import { focusEntity, tableOf, useFocusedEntity } from '@/editor/entityFocus'
import { cn } from '@/lib/utils'

const PILL = 'shrink-0 rounded px-1.5 py-0.5 font-mono text-2xs font-semibold'

function Field({ field }: { field: DataModelField }) {
  const points = field.fk ? tableOf(field.fk) : null

  return (
    <div
      // Pointing at a foreign key lights up the table it points at, wherever that block is.
      onMouseEnter={() => points && focusEntity(points)}
      onMouseLeave={() => points && focusEntity(null)}
      className={cn(
        'flex items-center gap-2.5 border-b border-line px-3 py-2 last:border-0',
        points && 'cursor-default hover:bg-raised/50',
      )}
    >
      <span className="grid size-4 shrink-0 place-items-center">
        {field.pk && <KeyRound className="size-3.5 text-question" aria-label="Primary key" />}
        {!field.pk && field.fk && <Link2 className="size-3.5 text-contract" aria-label="Foreign key" />}
      </span>

      <span
        className={cn(
          'w-40 shrink-0 truncate font-mono text-xs font-semibold',
          field.pk ? 'text-question' : field.fk ? 'text-contract' : 'text-ink',
        )}
      >
        {field.name}
      </span>

      <span className="min-w-0 flex-1 truncate font-mono text-xs text-ink-3">{field.type}</span>

      {field.notes && <span className="shrink-0 text-2xs text-ink-3">{field.notes}</span>}

      {field.pk && <span className={cn(PILL, 'bg-question-soft text-question')}>PK</span>}
      {field.fk && <span className={cn(PILL, 'bg-contract-soft text-contract')}>FK {field.fk}</span>}
      {!field.pk && !field.fk && !field.required && (
        <span className="shrink-0 text-2xs text-ink-3">nullable</span>
      )}
    </div>
  )
}

/**
 * A compact table is read at a glance; a wide one is reference the reviewer scrolls past. Past
 * this it opens on request, and the header still says the name and how many fields there are.
 */
const ALWAYS_OPEN_UP_TO = 6

/** One entity: its fields, its keys, and what it points at. */
export function DataModelBlock({ payload }: { payload: DataModelPayload }) {
  const fields = payload.fields ?? []
  const [open, setOpen] = useState(fields.length <= ALWAYS_OPEN_UP_TO)
  const relations = payload.relations ?? []
  const lit = useFocusedEntity() === payload.name.trim().toLowerCase()

  return (
    <section className="my-3.5 flex flex-col gap-3">
      <div
        data-entity={payload.name}
        className={cn(
          'overflow-hidden rounded-lg border bg-sunken transition-colors',
          lit ? 'border-contract ring-1 ring-contract' : 'border-line',
        )}
      >
        <header className="flex items-center gap-2.5 border-b border-line px-3 py-2.5">
          <button
            type="button"
            aria-label={open ? `Collapse ${payload.name}` : `Expand ${payload.name}`}
            onClick={() => setOpen((was) => !was)}
            className="grid size-4 shrink-0 place-items-center text-ink-3 hover:text-ink-2"
          >
            {open ? <ChevronDown className="size-3.5" aria-hidden /> : <ChevronRight className="size-3.5" aria-hidden />}
          </button>
          <Database className="size-3.5 shrink-0 text-contract" aria-hidden />
          <span className="min-w-0 flex-1 truncate font-mono text-doc font-semibold text-ink">{payload.name}</span>
          <span className="shrink-0 text-2xs text-ink-3">
            {fields.length} {fields.length === 1 ? 'field' : 'fields'}
          </span>
        </header>

        {open && fields.map((field, index) => <Field key={index} field={field} />)}
      </div>

      {relations.length > 0 && (
        <div className="flex flex-col gap-1.5">
          <span className="text-2xs uppercase tracking-wider text-ink-3">Relations</span>
          {relations.map((relation, index) => (
            <div
              key={index}
              onMouseEnter={() => focusEntity(relation.to)}
              onMouseLeave={() => focusEntity(null)}
              className="flex items-center gap-2 font-mono text-xs text-ink-2"
            >
              <span>{relation.from}</span>
              <span className={cn(PILL, 'bg-contract-soft text-contract')}>{relation.cardinality} →</span>
              <span>{relation.to}</span>
              {relation.notes && <span className="font-sans text-2xs text-ink-3">{relation.notes}</span>}
            </div>
          ))}
        </div>
      )}

      {payload.notes && <p className="text-doc text-ink-3">{payload.notes}</p>}
    </section>
  )
}
