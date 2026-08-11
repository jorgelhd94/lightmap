import { Link } from 'react-router-dom'

import { cn } from '@/lib/utils'

/**
 * The mark alone, which is all the rail has room for. Deliberately not an accent: wearing brand
 * made it read as the selected app, sitting one tile above the app that actually was.
 */
export function BrandMark({ className }: { className?: string }) {
  return (
    <Link
      to="/plans"
      aria-label="LightMap"
      className={cn(
        'grid size-10 shrink-0 place-items-center rounded-xl bg-ink shadow-e2 outline-none focus-visible:ring-2 focus-visible:ring-ring',
        className,
      )}
    >
      <svg viewBox="0 0 32 32" className="size-[1.15rem] text-canvas" aria-hidden>
        <g stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" fill="none" opacity="0.85">
          <path d="M10 10 L10 22" />
          <path d="M10 10 L22 10" />
          <path d="M10 22 L22 22" />
        </g>
        <g fill="currentColor">
          <circle cx="10" cy="10" r="4" />
          <circle cx="22" cy="10" r="4" />
          <circle cx="10" cy="22" r="4" />
          <circle cx="22" cy="22" r="4" />
        </g>
      </svg>
    </Link>
  )
}
