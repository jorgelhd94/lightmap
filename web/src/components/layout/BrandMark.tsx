import { Link } from 'react-router-dom'

import { cn } from '@/lib/utils'

export function BrandMark({ className }: { className?: string }) {
  return (
    <Link
      to="/plans"
      className={cn(
        'group flex items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring',
        className,
      )}
    >
      <span className="relative grid size-7 shrink-0 place-items-center overflow-hidden rounded-[0.45rem] bg-gradient-to-br from-brand-hi to-brand shadow-e2">
        <span className="absolute inset-x-0 top-0 h-1/2 bg-white/20" aria-hidden />
        <svg viewBox="0 0 32 32" className="relative size-4 text-white" aria-hidden>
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
      </span>

      <span className="flex min-w-0 flex-col leading-none">
        <span className="text-[0.9375rem] font-semibold tracking-tight text-ink">LightMap</span>
        <span className="mt-0.5 text-2xs text-ink-3">plan review</span>
      </span>
    </Link>
  )
}
