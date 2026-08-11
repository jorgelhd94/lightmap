import { ChevronDown, ChevronRight } from 'lucide-react'
import { useState } from 'react'

import { Highlighted } from '@/editor/highlight'

type Json = string | number | boolean | null | Json[] | { [key: string]: Json }

const isBranch = (value: Json): value is Json[] | { [key: string]: Json } =>
  value !== null && typeof value === 'object'

function Leaf({ value }: { value: Json }) {
  if (typeof value === 'string') return <span className="text-success">&quot;{value}&quot;</span>
  if (typeof value === 'number') return <span className="text-question">{value}</span>
  return <span className="text-flow">{String(value)}</span>
}

function Branch({ label, value, depth }: { label?: string; value: Json; depth: number }) {
  const [open, setOpen] = useState(depth < 2)

  if (!isBranch(value)) {
    return (
      <div className="flex gap-1.5 pl-4" style={{ marginLeft: `${depth * 0.75}rem` }}>
        {label !== undefined && <span className="text-ink">{label}:</span>}
        <Leaf value={value} />
      </div>
    )
  }

  const entries: [string, Json][] = Array.isArray(value)
    ? value.map((item, index) => [String(index), item])
    : Object.entries(value)
  const [open_, close] = Array.isArray(value) ? ['[', ']'] : ['{', '}']

  return (
    <div style={{ marginLeft: `${depth * 0.75}rem` }}>
      <button
        type="button"
        aria-label={open ? 'Collapse' : 'Expand'}
        onClick={() => setOpen((was) => !was)}
        className="flex items-center gap-1 text-ink-3 hover:text-ink-2"
      >
        {open ? <ChevronDown className="size-3" aria-hidden /> : <ChevronRight className="size-3" aria-hidden />}
        {label !== undefined && <span className="text-ink">{label}:</span>}
        <span className="text-ink-2">{open ? open_ : `${open_}…${close}`}</span>
      </button>

      {open && (
        <>
          {entries.map(([key, item]) => (
            <Branch key={key} label={key} value={item} depth={depth + 1} />
          ))}
          <div className="pl-4 text-ink-2">{close}</div>
        </>
      )}
    </div>
  )
}

/**
 * A JSON example, read as a shape rather than as a wall of text. The payload stores it as a
 * string, so anything that does not parse falls back to being highlighted as-is — an agent's
 * "example" is prose often enough that refusing to show it would be worse.
 */
export function JsonTree({ source }: { source: string }) {
  let parsed: Json
  try {
    parsed = JSON.parse(source) as Json
  } catch {
    return (
      <div className="whitespace-pre-wrap break-words">
        <Highlighted code={source} language="json" />
      </div>
    )
  }

  return <Branch value={parsed} depth={0} />
}
