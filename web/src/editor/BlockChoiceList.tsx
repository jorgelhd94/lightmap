import type { BlockChoice, BlockGroup } from '@/editor/BlockMenu'
import { cn } from '@/lib/utils'

interface BlockChoiceListProps {
  groups: BlockGroup[]
  onChoose: (choice: BlockChoice) => void
  /** Index into the flattened choices, for the keyboard. Undefined when there is no keyboard. */
  active?: number
}

/** The same list behind the + and behind "/", so the two can never drift apart. */
export function BlockChoiceList({ groups, onChoose, active }: BlockChoiceListProps) {
  let index = -1

  return (
    <>
      {groups.map((group) => (
        <div key={group.title}>
          <p className="px-2 pb-1 pt-1.5 text-2xs uppercase tracking-wider text-ink-3">
            {group.title}
          </p>
          {group.choices.map((choice) => {
            index += 1
            const highlighted = index === active
            return (
              <button
                key={choice.label}
                type="button"
                data-active={highlighted || undefined}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => onChoose(choice)}
                className={cn(
                  'flex w-full items-center gap-2.5 rounded px-2 py-1.5 text-left text-sm transition-colors',
                  highlighted ? 'bg-raised text-ink' : 'text-ink-2 hover:bg-raised hover:text-ink',
                )}
              >
                <choice.icon className="size-4 shrink-0 text-ink-3" aria-hidden />
                <span className="flex-1">{choice.label}</span>
                {choice.shortcut && (
                  <span className="font-mono text-2xs text-ink-3">{choice.shortcut}</span>
                )}
              </button>
            )
          })}
        </div>
      ))}
    </>
  )
}
