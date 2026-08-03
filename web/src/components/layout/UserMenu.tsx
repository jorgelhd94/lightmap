import { ChevronDown, Lock } from 'lucide-react'

import { useCurrentUser } from '@/api/queries'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'

export function UserMenu() {
  const { data: user } = useCurrentUser()

  if (!user) return <Skeleton className="h-8 w-8 rounded-full" />

  const name = user.name || user.githubLogin

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="flex h-8 items-center gap-2 rounded-md pl-1 pr-1.5 text-sm text-ink-2 transition-colors hover:bg-raised hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
        <Avatar className="size-6">
          <AvatarImage src={user.avatarUrl} alt="" />
          <AvatarFallback className="bg-raised text-2xs font-medium text-ink-2">
            {name.slice(0, 2).toUpperCase()}
          </AvatarFallback>
        </Avatar>
        <span className="hidden max-w-32 truncate sm:inline">{name}</span>
        <ChevronDown className="size-3.5 text-ink-3" />
      </DropdownMenuTrigger>

      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel className="flex flex-col gap-0.5">
          <span className="text-sm font-medium text-ink">{name}</span>
          <span className="font-mono text-2xs font-normal text-ink-3">{user.githubLogin}</span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        {/* Honest about where identity comes from today: the server stamps every
            UI action with LIGHTEN_LOCAL_USER until the GitHub App lands. */}
        <DropdownMenuItem disabled className="gap-2 text-2xs">
          <Lock className="size-3.5" />
          Local identity · GitHub sign-in pending
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
