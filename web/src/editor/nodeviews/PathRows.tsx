import { Plus, X } from 'lucide-react'
import { useEffect, useRef } from 'react'

import { cn } from '@/lib/utils'

interface PathRowsProps {
  values: string[]
  onChange: (values: string[]) => void
  placeholder: string
  /** Marks the group these rows belong to, so a screen reader hears which list it is in. */
  label: string
  className?: string
}

/**
 * A column of paths that behaves like the document around it: Enter opens the next row, Backspace
 * on an empty one closes it. Without that it is a form, and a form in the middle of a document is
 * something a reviewer stops reading at.
 */
export function PathRows({ values, onChange, placeholder, label, className }: PathRowsProps) {
  const rows = useRef<(HTMLInputElement | null)[]>([])
  const shown = values.length > 0 ? values : ['']

  // Asked for during a keystroke, granted after the render that creates the row. A frame is not
  // enough: the new input does not exist yet, so the next character lands in the old one.
  const wanted = useRef<number | null>(null)
  const focus = (index: number) => {
    wanted.current = index
  }

  useEffect(() => {
    if (wanted.current === null) return
    rows.current[wanted.current]?.focus()
    wanted.current = null
  })

  const replace = (index: number, value: string) => {
    const next = [...shown]
    next[index] = value
    onChange(next)
  }

  const onKeyDown = (index: number) => (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault()
      const next = [...shown]
      next.splice(index + 1, 0, '')
      onChange(next)
      focus(index + 1)
      return
    }
    if (event.key === 'Backspace' && shown[index] === '' && shown.length > 1) {
      event.preventDefault()
      onChange(shown.filter((_, at) => at !== index))
      focus(Math.max(0, index - 1))
    }
  }

  return (
    <div className={cn('flex flex-col gap-0.5', className)}>
      {shown.map((value, index) => (
        <div key={index} className="group/row flex items-center gap-1">
          <input
            ref={(node) => {
              rows.current[index] = node
            }}
            value={value}
            onChange={(event) => replace(index, event.target.value)}
            onKeyDown={onKeyDown(index)}
            placeholder={placeholder}
            aria-label={`${label} ${index + 1}`}
            className="min-w-0 flex-1 bg-transparent font-mono text-[0.8125rem] text-ink outline-none placeholder:font-sans placeholder:text-ink-3"
          />
          {shown.length > 1 && (
            <button
              type="button"
              aria-label={`Remove ${label} ${index + 1}`}
              onClick={() => onChange(shown.filter((_, at) => at !== index))}
              className="grid size-5 shrink-0 place-items-center rounded text-ink-3 opacity-0 transition hover:bg-raised hover:text-ink-2 group-hover/row:opacity-100"
            >
              <X className="size-3.5" aria-hidden />
            </button>
          )}
        </div>
      ))}

      <button
        type="button"
        onClick={() => onChange([...shown, ''])}
        className="mt-0.5 flex w-fit items-center gap-1 rounded text-2xs text-ink-3 transition-colors hover:text-ink-2"
      >
        <Plus className="size-3" aria-hidden />
        Add
      </button>
    </div>
  )
}
