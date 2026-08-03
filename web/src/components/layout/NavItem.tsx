import type { LucideIcon } from 'lucide-react'
import { NavLink } from 'react-router-dom'

import { cn } from '@/lib/utils'

interface NavItemProps {
  to: string
  icon?: LucideIcon
  label: string
  title?: string
  count?: number
  /** Colour for the count pill when it is worth pulling the eye. */
  countClassName?: string
  active?: boolean
  onNavigate?: () => void
}

export function NavItem({
  to,
  icon: Icon,
  label,
  title,
  count,
  countClassName,
  active,
  onNavigate,
}: NavItemProps) {
  return (
    <NavLink
      to={to}
      end
      title={title}
      onClick={onNavigate}
      className={({ isActive }) =>
        cn(
          'group relative flex h-8 items-center gap-2.5 rounded-md px-2.5 text-sm outline-none transition-colors',
          'focus-visible:ring-2 focus-visible:ring-ring',
          (active ?? isActive)
            ? 'bg-raised font-medium text-ink'
            : 'text-ink-2 hover:bg-raised/60 hover:text-ink',
        )
      }
    >
      {({ isActive }) => (
        <>
          <span
            className={cn(
              'absolute left-0 top-1/2 h-4 w-0.5 -translate-y-1/2 rounded-r-full bg-brand transition-opacity',
              (active ?? isActive) ? 'opacity-100' : 'opacity-0',
            )}
            aria-hidden
          />
          {Icon && <Icon className="size-4 shrink-0 text-ink-3 group-hover:text-ink-2" />}
          <span className="min-w-0 flex-1 truncate">{label}</span>
          {count !== undefined && count > 0 && (
            <span
              className={cn(
                'tabular shrink-0 rounded px-1.5 py-0.5 text-2xs font-medium',
                countClassName ?? 'bg-raised text-ink-3 group-hover:text-ink-2',
              )}
            >
              {count}
            </span>
          )}
        </>
      )}
    </NavLink>
  )
}
