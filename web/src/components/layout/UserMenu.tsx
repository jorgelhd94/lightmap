import { ShieldCheck } from 'lucide-react'

import { useCurrentUser } from '@/api/queries'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { Skeleton } from '@/components/ui/skeleton'

/**
 * Who the actions are attributed to. Not a menu and not a session: there is one identity and no
 * way to sign in or out, because the server binds to 127.0.0.1 on the owner's own machine. The
 * second line says so, where a product with accounts would put an email.
 */
export function UserMenu() {
  const { data: user } = useCurrentUser()

  if (!user) return <Skeleton className="h-12 w-full rounded-md" />

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <SidebarMenuButton size="lg" tooltip="Local identity · no sign-in" className="cursor-default">
          <Avatar className="size-8 rounded-lg">
            <AvatarFallback className="rounded-lg bg-raised text-2xs font-medium text-ink-2">
              {user.name.slice(0, 2).toUpperCase()}
            </AvatarFallback>
          </Avatar>
          <div className="grid flex-1 text-left leading-tight">
            <span className="truncate text-sm font-medium text-ink">{user.name}</span>
            <span className="truncate text-2xs text-ink-3">Local · no sign-in</span>
          </div>
          <ShieldCheck className="ml-auto size-3.5 text-ink-3" aria-hidden />
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
