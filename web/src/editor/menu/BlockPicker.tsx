import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { BLOCK_GROUPS, BLOCK_ITEMS } from '@/editor/menu/blockItems'
import type { BlockType } from '@/api/types'
import { ACCENT, BLOCK_META } from '@/lib/blockMeta'
import { cn } from '@/lib/utils'

/** Notion's shape: grouped rows, icon left, the shortcut hint right-aligned. */
export function BlockPicker({ onPick }: { onPick: (type: BlockType) => void }) {
  return (
    <Command className="w-64 bg-overlay">
      <CommandInput placeholder="Type to search" className="h-9 text-sm" />
      <CommandList className="max-h-72">
        <CommandEmpty className="py-4 text-center text-2xs text-ink-3">No block</CommandEmpty>
        {BLOCK_GROUPS.map((group) => (
          <CommandGroup key={group} heading={group}>
            {BLOCK_ITEMS.filter((item) => item.group === group).map((item) => {
              const meta = BLOCK_META[item.type]
              const accent = ACCENT[meta.accent]
              return (
                <CommandItem
                  key={item.type}
                  value={`${item.label} ${item.type} ${item.hint}`}
                  onSelect={() => onPick(item.type)}
                  className="gap-2.5"
                >
                  <span
                    className={cn('grid size-5 shrink-0 place-items-center rounded', accent.bg, accent.text)}
                    aria-hidden
                  >
                    <meta.icon className="size-3" />
                  </span>
                  <span className="min-w-0 flex-1 truncate text-sm text-ink">{item.label}</span>
                  <span className="shrink-0 text-2xs text-ink-3">{item.hint}</span>
                </CommandItem>
              )
            })}
          </CommandGroup>
        ))}
      </CommandList>
    </Command>
  )
}
