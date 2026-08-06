import { useEffect, useRef, useState, type RefObject } from 'react'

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
  useAutoSize(ref, draft)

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

/**
 * Grows the field to its text. Measured again when the column changes width or the webfont swaps
 * in — the same sentence needs a different number of lines, and a stale height clips it.
 */
function useAutoSize(ref: RefObject<HTMLTextAreaElement | null>, value: string) {
  useEffect(() => {
    const node = ref.current
    if (!node?.parentElement) return

    const fit = () => {
      node.style.height = 'auto'
      node.style.height = `${node.scrollHeight}px`
    }
    fit()

    // Width only: growing the field changes the parent's height, and reacting to that would loop.
    let width = node.parentElement.clientWidth
    const observer = new ResizeObserver(() => {
      const next = node.parentElement?.clientWidth ?? width
      if (next === width) return
      width = next
      fit()
    })
    observer.observe(node.parentElement)
    void document.fonts?.ready.then(fit)

    return () => observer.disconnect()
  }, [ref, value])
}
