import { Eye, Pencil } from 'lucide-react'

import { cn } from '@/lib/utils'

type Mode = 'read' | 'edit'

const MODES: { value: Mode; label: string; icon: typeof Eye }[] = [
  { value: 'read', label: 'Read', icon: Eye },
  { value: 'edit', label: 'Edit', icon: Pencil },
]

/** Editing shows the markdown source, so reading and writing are two deliberate states. */
export function ModeToggle({ mode, onChange }: { mode: Mode; onChange: (mode: Mode) => void }) {
  return (
    <div className="inline-flex rounded-md border border-line p-0.5" role="group">
      {MODES.map((item) => (
        <button
          key={item.value}
          type="button"
          onClick={() => onChange(item.value)}
          aria-pressed={mode === item.value}
          className={cn(
            'flex items-center gap-1 rounded px-2 py-1 text-2xs transition-colors',
            mode === item.value ? 'bg-raised text-ink' : 'text-ink-3 hover:text-ink',
          )}
        >
          <item.icon className="size-3" aria-hidden />
          {item.label}
        </button>
      ))}
    </div>
  )
}
