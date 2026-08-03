const FLOWCHART = /^\s*(flowchart|graph)\b/m
const ESCAPED_BREAK = /\\n|<br\s*\/?>/gi

/** Only mermaid itself reads `\n` and `<br>`; the hand-drawn renderer needs a real newline. */
export function normalizeMermaid(source: string): string {
  return source
    .split('"')
    .map((part, index) => (index % 2 === 1 ? part.replace(ESCAPED_BREAK, '\n') : part))
    .join('"')
}

/** Repairs the mermaid an LLM tends to emit; null when there was nothing to change. */
export function repairMermaid(source: string): string | null {
  if (!FLOWCHART.test(source)) return null
  const quoted = source.split('\n').map(quoteEdgeLabels).join('\n')
  return quoted === source ? null : normalizeMermaid(quoted)
}

// Mermaid's flowchart grammar rejects `(`, `[` and `{` in bare edge text: `-->|call()|` fails.
function quoteEdgeLabels(line: string): string {
  let out = ''
  let quoted = false

  for (let i = 0; i < line.length; i += 1) {
    const char = line.charAt(i)
    if (char === '"') quoted = !quoted

    if (char !== '|' || quoted) {
      out += char
      continue
    }

    const close = closingPipe(line, i + 1)
    if (close === -1) {
      out += char
      continue
    }

    out += `|${quoteLabel(line.slice(i + 1, close))}|`
    i = close
  }

  return out
}

function closingPipe(line: string, from: number): number {
  let quoted = false

  for (let i = from; i < line.length; i += 1) {
    const char = line.charAt(i)
    if (char === '"') quoted = !quoted
    else if (char === '|' && !quoted) return i
  }

  return -1
}

function quoteLabel(label: string): string {
  const trimmed = label.trim()
  if (trimmed.length < 2) return label
  if (trimmed.startsWith('"') && trimmed.endsWith('"')) return label
  return `"${label.replaceAll('"', '#quot;')}"`
}
