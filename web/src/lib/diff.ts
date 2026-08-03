export type DiffLineKind = 'add' | 'remove' | 'meta' | 'context'

export function classifyDiffLine(line: string): DiffLineKind {
  if (line.startsWith('+++') || line.startsWith('---') || line.startsWith('@@')) return 'meta'
  if (line.startsWith('+')) return 'add'
  if (line.startsWith('-')) return 'remove'
  return 'context'
}

export function diffStats(patch: string): { added: number; removed: number } {
  let added = 0
  let removed = 0

  for (const line of patch.split('\n')) {
    const kind = classifyDiffLine(line)
    if (kind === 'add') added += 1
    else if (kind === 'remove') removed += 1
  }

  return { added, removed }
}
