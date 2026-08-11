import { Search } from 'lucide-react'

/** Dressed as a field because that is what it opens; the shortcut is on it so nobody has to learn it. */
export function SearchButton({ onClick }: { onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="flex w-full items-center gap-2 rounded-lg border border-line bg-sunken px-2.5 py-2 text-left text-sm text-ink-3 outline-none transition-colors hover:border-line-strong hover:text-ink-2 focus-visible:ring-2 focus-visible:ring-ring"
    >
      <Search className="size-4 shrink-0" aria-hidden />
      <span className="flex-1 truncate">Search</span>
      <kbd className="rounded border border-line bg-raised px-1.5 py-0.5 font-mono text-2xs text-ink-3">
        ⌘K
      </kbd>
    </button>
  )
}
