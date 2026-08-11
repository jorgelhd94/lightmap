import { Check, type LucideIcon } from 'lucide-react'

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

export interface Kind<T extends string> {
  value: T
  label: string
  icon: LucideIcon
  text: string
}

interface KindPickerProps<T extends string> {
  kinds: Kind<T>[]
  value: T
  onChange: (value: T) => void
  /** Names what is being picked, since the trigger is only an icon. */
  label: string
}

/**
 * The icon on a callout or a risk is also the control that changes it: the classification is
 * part of the block, so it has to be editable in place like everything else on the page.
 */
export function KindPicker<T extends string>({ kinds, value, onChange, label }: KindPickerProps<T>) {
  const current = kinds.find((kind) => kind.value === value) ?? kinds[0]
  if (!current) return null
  const Icon = current.icon

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          aria-label={`${label}: ${current.label}`}
          className={cn(
            'grid size-6 shrink-0 place-items-center rounded transition-colors hover:bg-raised',
            current.text,
          )}
        >
          <Icon className="size-4" aria-hidden />
        </button>
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start" className="w-44 border-line bg-overlay p-1">
        {kinds.map((kind) => (
          <DropdownMenuItem
            key={kind.value}
            onSelect={() => onChange(kind.value)}
            className="gap-2.5 text-sm text-ink-2 focus:bg-raised focus:text-ink"
          >
            <kind.icon className={cn('size-4 shrink-0', kind.text)} aria-hidden />
            <span className="flex-1">{kind.label}</span>
            {kind.value === value && <Check className="size-3.5 text-ink-3" aria-hidden />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
