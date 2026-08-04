import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react'

import { cn } from '@/lib/utils'

interface EditableProseProps {
  value: string
  onSave: (value: string) => void
  /** How the text reads when nobody is editing it. */
  children: ReactNode
  editable?: boolean
  placeholder?: string
  className?: string
  /** Kept in sync with how the rendered text looks, or committing jumps the layout. */
  inputClassName?: string
  singleLine?: boolean
}

export function EditableProse({
  value,
  onSave,
  children,
  editable = true,
  placeholder = 'Empty',
  className,
  inputClassName,
  singleLine = false,
}: EditableProseProps) {
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(value)
  const box = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    if (!editing) setDraft(value)
  }, [value, editing])

  useLayoutEffect(() => {
    const node = box.current
    if (!editing || !node) return
    node.style.height = 'auto'
    node.style.height = `${node.scrollHeight}px`
  }, [editing, draft])

  const commit = () => {
    setEditing(false)
    const next = draft.trim()
    if (next !== value.trim()) onSave(next)
  }

  if (!editable) return <>{children}</>

  if (editing) {
    return (
      <textarea
        ref={box}
        value={draft}
        autoFocus
        rows={1}
        spellCheck={false}
        onChange={(event) => setDraft(event.target.value)}
        onBlur={commit}
        onKeyDown={(event) => {
          if (event.key === 'Escape') {
            setDraft(value)
            setEditing(false)
          }
          if (event.key === 'Enter' && (singleLine || event.metaKey || event.ctrlKey)) {
            event.preventDefault()
            commit()
          }
        }}
        className={cn(
          'w-full resize-none rounded-md border border-brand/40 bg-sunken px-2 py-1 outline-none',
          'focus:border-brand focus:ring-2 focus:ring-ring/40',
          inputClassName,
        )}
      />
    )
  }

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={() => setEditing(true)}
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          setEditing(true)
        }
      }}
      className={cn(
        'cursor-text rounded-md px-2 py-1 -mx-2 transition-colors',
        'hover:bg-raised/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50',
        className,
      )}
    >
      {value.trim() ? children : <span className="text-ink-3 italic">{placeholder}</span>}
    </div>
  )
}
