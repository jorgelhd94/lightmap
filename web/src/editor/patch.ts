export type RowKind = 'meta' | 'add' | 'del' | 'context'

export interface DiffRow {
  kind: RowKind
  /** Null on the side the row does not exist in, which is what puts the gutters out of step. */
  oldNo: number | null
  newNo: number | null
  text: string
}

const HUNK = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/

/** A unified patch, read into rows that know their line number on each side. */
export function parsePatch(patch: string): DiffRow[] {
  const rows: DiffRow[] = []
  let oldNo = 0
  let newNo = 0

  for (const line of patch.split('\n')) {
    const hunk = HUNK.exec(line)
    if (hunk) {
      oldNo = Number(hunk[1])
      newNo = Number(hunk[2])
      rows.push({ kind: 'meta', oldNo: null, newNo: null, text: line })
      continue
    }
    // "+++" and "---" name the files rather than a change, so they are tested first.
    if (line.startsWith('+++') || line.startsWith('---') || line.startsWith('diff ') || line.startsWith('index ')) {
      rows.push({ kind: 'meta', oldNo: null, newNo: null, text: line })
      continue
    }
    if (line.startsWith('+')) {
      rows.push({ kind: 'add', oldNo: null, newNo: newNo++, text: line.slice(1) })
      continue
    }
    if (line.startsWith('-')) {
      rows.push({ kind: 'del', oldNo: oldNo++, newNo: null, text: line.slice(1) })
      continue
    }
    rows.push({ kind: 'context', oldNo: oldNo++, newNo: newNo++, text: line.replace(/^ /, '') })
  }
  return rows
}

export const countChanges = (rows: DiffRow[]) => ({
  added: rows.filter((row) => row.kind === 'add').length,
  removed: rows.filter((row) => row.kind === 'del').length,
})

export interface SplitRow {
  left: DiffRow | null
  right: DiffRow | null
}

/**
 * The two columns of a side-by-side view. A run of removals is zipped against the run of additions
 * that follows it, so a rewritten line sits opposite the line it replaced instead of below it.
 */
export function splitRows(rows: DiffRow[]): SplitRow[] {
  const out: SplitRow[] = []
  let at = 0

  while (at < rows.length) {
    const row = rows[at]
    if (!row) break

    if (row.kind === 'del' || row.kind === 'add') {
      const removed: DiffRow[] = []
      const added: DiffRow[] = []
      while (rows[at]?.kind === 'del') removed.push(rows[at++] as DiffRow)
      while (rows[at]?.kind === 'add') added.push(rows[at++] as DiffRow)
      for (let i = 0; i < Math.max(removed.length, added.length); i++) {
        out.push({ left: removed[i] ?? null, right: added[i] ?? null })
      }
      continue
    }

    out.push({ left: row, right: row })
    at += 1
  }
  return out
}
