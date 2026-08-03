import type { ReactNode } from 'react'

import { Label } from '@/components/ui/label'

interface FieldRowProps {
  label: string
  htmlFor?: string
  hint?: string
  children: ReactNode
}

export function FieldRow({ label, htmlFor, hint, children }: FieldRowProps) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={htmlFor} className="text-xs font-medium text-ink-2">
        {label}
      </Label>
      {children}
      {hint && <p className="text-2xs text-ink-3">{hint}</p>}
    </div>
  )
}
