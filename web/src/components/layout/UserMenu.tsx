import { useCurrentUser } from '@/api/queries'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Skeleton } from '@/components/ui/skeleton'

/**
 * Who the actions are attributed to. Not a menu and not a session: there is one identity and no
 * way to sign in or out, because the server binds to 127.0.0.1 on the owner's own machine.
 */
export function UserMenu() {
  const { data: user } = useCurrentUser()

  if (!user) return <Skeleton className="h-8 w-24 rounded-md" />

  return (
    <div className="flex h-8 items-center gap-2 px-1 text-sm text-ink-2">
      <Avatar className="size-6">
        <AvatarFallback className="bg-raised text-2xs font-medium text-ink-2">
          {user.name.slice(0, 2).toUpperCase()}
        </AvatarFallback>
      </Avatar>
      <span className="max-w-32 truncate">{user.name}</span>
    </div>
  )
}
