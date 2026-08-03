import { useLayoutEffect, useRef, useState } from 'react'

import { Markdown } from '@/components/common/Markdown'
import { cn } from '@/lib/utils'

interface ClampedProseProps {
  children: string
  lines?: number
  className?: string
}

export function ClampedProse({ children, lines = 4, className }: ClampedProseProps) {
  const host = useRef<HTMLDivElement>(null)
  const [clampable, setClampable] = useState(false)
  const [expanded, setExpanded] = useState(false)

  // Latched: expanding removes the overflow that proved it was clampable, and
  // measuring again would hide the control that collapses it back.
  useLayoutEffect(() => {
    const node = host.current
    if (!node || expanded) return
    const measure = () => {
      if (node.scrollHeight - node.clientHeight > 4) setClampable(true)
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(node)
    return () => observer.disconnect()
  }, [children, expanded])

  return (
    <div className="space-y-1">
      <div
        ref={host}
        className={cn('relative', !expanded && 'overflow-hidden')}
        style={!expanded ? { maxHeight: `${lines * 1.5}rem` } : undefined}
      >
        <Markdown className={className}>{children}</Markdown>
        {!expanded && clampable && (
          <span className="pointer-events-none absolute inset-x-0 bottom-0 h-8 bg-gradient-to-t from-surface to-transparent" />
        )}
      </div>

      {clampable && (
        <button
          type="button"
          onClick={() => setExpanded((open) => !open)}
          className="text-2xs font-medium text-ink-3 transition-colors hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {expanded ? 'Show less' : 'Show more'}
        </button>
      )}
    </div>
  )
}
