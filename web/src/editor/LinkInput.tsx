import { Check, Trash2 } from 'lucide-react'
import { useState } from 'react'

interface LinkInputProps {
  /** The href already on the selection, so editing one starts from what it is. */
  href: string
  onSubmit: (href: string) => void
  onRemove: () => void
  onCancel: () => void
}

/** The link half of the selection toolbar: it takes the place of the buttons rather than floating. */
export function LinkInput({ href, onSubmit, onRemove, onCancel }: LinkInputProps) {
  const [value, setValue] = useState(href)

  const submit = () => {
    const trimmed = value.trim()
    if (trimmed) onSubmit(trimmed)
    else onRemove()
  }

  return (
    <div className="flex items-center gap-1">
      <input
        // The selection has to survive the typing, so focus moves here without the editor losing it.
        autoFocus
        value={value}
        onChange={(event) => setValue(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') submit()
          if (event.key === 'Escape') onCancel()
          event.stopPropagation()
        }}
        placeholder="https://"
        className="w-56 bg-transparent px-2 py-1 text-sm text-ink outline-none placeholder:text-ink-3"
      />
      <button
        type="button"
        aria-label="Apply link"
        onClick={submit}
        className="grid size-7 place-items-center rounded text-ink-2 transition-colors hover:bg-raised hover:text-ink"
      >
        <Check className="size-4" aria-hidden />
      </button>
      {href && (
        <button
          type="button"
          aria-label="Remove link"
          onClick={onRemove}
          className="grid size-7 place-items-center rounded text-ink-2 transition-colors hover:bg-raised hover:text-danger"
        >
          <Trash2 className="size-4" aria-hidden />
        </button>
      )}
    </div>
  )
}
