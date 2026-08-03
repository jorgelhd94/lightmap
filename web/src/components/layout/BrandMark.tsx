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
        <svg viewBox="0 0 24 24" className="relative size-4 text-white" aria-hidden>
          <path
            d="M13.2 2.4 4.8 13.2h5.4l-.6 8.4 8.4-10.8h-5.4l.6-8.4Z"
            fill="currentColor"
            stroke="currentColor"
            strokeWidth="1.2"
            strokeLinejoin="round"
          />
        </svg>
      </span>

      <span className="flex min-w-0 flex-col leading-none">
        <span className="text-[0.9375rem] font-semibold tracking-tight text-ink">lighten</span>
        <span className="mt-0.5 text-2xs text-ink-3">plan review</span>
      </span>
    </Link>
  )
}
