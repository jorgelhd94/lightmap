import { useEffect, useRef, useState } from 'react'

interface ProseFieldProps {
  value: string
  editable: boolean
  placeholder: string
  className: string
  /** The domain rejects anything longer, so the field stops before the save can fail. */
  maxLength?: number
  onSave: (value: string) => void
}

/**
 * A field of the plan rather than a block of the document: the title and the summary, which is
 * why they live above the editor. Enter commits instead of making a line — blocks live below.
 */
export function ProseField({
  value,
  editable,
  placeholder,
  className,
  maxLength,
  onSave,
}: ProseFieldProps) {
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
    if (!value) return null
    return <div className={className}>{value}</div>
  }

  return (
    <textarea
      ref={ref}
      value={draft}
      rows={1}
      maxLength={maxLength}
      placeholder={placeholder}
      onChange={(event) => setDraft(event.target.value)}
      onBlur={() => draft.trim() !== value && onSave(draft.trim())}
      onKeyDown={(event) => {
        if (event.key === 'Escape') {
          setDraft(value)
          event.currentTarget.blur()
        }
        if (event.key === 'Enter') {
          event.preventDefault()
          event.currentTarget.blur()
        }
      }}
      className={`${className} w-full resize-none overflow-hidden bg-transparent outline-none placeholder:text-ink-3`}
    />
  )
}
