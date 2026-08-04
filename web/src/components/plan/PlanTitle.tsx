import { useEffect, useRef, useState } from 'react'

interface PlanTitleProps {
  value: string
  editable: boolean
  placeholder: string
  className: string
  onSave: (value: string) => void
}

/**
 * The title and the summary are not blocks: they are fields of the plan, so they live above the
 * document and never enter its schema. A textarea rather than an input, because both wrap.
 */
export function PlanTitle({ value, editable, placeholder, className, onSave }: PlanTitleProps) {
  const [draft, setDraft] = useState(value)
  const ref = useRef<HTMLTextAreaElement>(null)

  useEffect(() => setDraft(value), [value])

  useEffect(() => {
    const node = ref.current
    if (!node) return
    node.style.height = 'auto'
    node.style.height = `${node.scrollHeight}px`
  }, [draft])

  if (!editable) {
    return <div className={className}>{value || <span className="text-ink-3">{placeholder}</span>}</div>
  }

  return (
    <textarea
      ref={ref}
      value={draft}
      rows={1}
      placeholder={placeholder}
      onChange={(event) => setDraft(event.target.value)}
      onBlur={() => draft !== value && onSave(draft.trim())}
      onKeyDown={(event) => {
        if (event.key === 'Escape') {
          setDraft(value)
          event.currentTarget.blur()
        }
        // Enter never makes a new line here; the document below is where blocks live.
        if (event.key === 'Enter') {
          event.preventDefault()
          event.currentTarget.blur()
        }
      }}
      className={`${className} w-full resize-none overflow-hidden bg-transparent outline-none placeholder:text-ink-3`}
    />
  )
}
