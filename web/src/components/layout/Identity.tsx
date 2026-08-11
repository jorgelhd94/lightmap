import { ShieldCheck } from 'lucide-react'

import { useCurrentUser } from '@/api/queries'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Skeleton } from '@/components/ui/skeleton'

/**
 * Who the actions are attributed to. Not a menu and not a session: there is one identity and no
 * way to sign in or out, because the server binds to 127.0.0.1 on the owner's own machine. The
 * second line says so, where a product with accounts would put an email.
 */
export function Identity() {
  const { data: user } = useCurrentUser()

  if (!user) return <Skeleton className="h-9 w-full rounded-lg" />

  return (
    <div className="flex items-center gap-2 rounded-lg px-1.5 py-1">
      <Avatar className="size-7 rounded-lg">
        <AvatarFallback className="rounded-lg bg-raised text-2xs font-medium text-ink-2">
          {user.name.slice(0, 2).toUpperCase()}
        </AvatarFallback>
      </Avatar>
      <div className="grid min-w-0 flex-1 leading-tight">
        <span className="truncate text-xs font-medium text-ink">{user.name}</span>
        <span className="truncate text-2xs text-ink-3">Local · no sign-in</span>
      </div>
      <ShieldCheck className="size-3.5 shrink-0 text-ink-3" aria-hidden />
    </div>
  )
}
