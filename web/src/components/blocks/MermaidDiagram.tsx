import { useEffect, useId, useState } from 'react'

import { tokenHex } from '@/lib/color'
import { normalizeMermaid, repairMermaid } from '@/lib/mermaid'

// mermaid is heavy, so it loads only for plans that actually contain a diagram.
let mermaidReady: Promise<typeof import('mermaid').default> | null = null

/** Reads a design token so the diagram theme cannot drift from the app theme. */
const token = tokenHex

function loadMermaid() {
  if (!mermaidReady) {
    mermaidReady = import('mermaid').then(({ default: mermaid }) => {
      mermaid.initialize({
        startOnLoad: false,
        // strict disables HTML labels and click handlers in agent-supplied syntax.
        securityLevel: 'strict',
        theme: 'dark',
        darkMode: true,
        fontFamily: "'Inter Variable', ui-sans-serif, system-ui, sans-serif",
        themeVariables: {
          background: token('--surface'),
          mainBkg: token('--raised'),
          primaryColor: token('--raised'),
          primaryTextColor: token('--ink'),
          primaryBorderColor: token('--line-strong'),
          secondaryColor: token('--brand-soft'),
          secondaryBorderColor: token('--brand'),
          tertiaryColor: token('--sunken'),
          tertiaryBorderColor: token('--line'),
          lineColor: token('--ink-3'),
          textColor: token('--ink-2'),
          nodeBorder: token('--line-strong'),
          clusterBkg: token('--sunken'),
          clusterBorder: token('--line'),
          titleColor: token('--ink'),
          edgeLabelBackground: token('--surface'),
          actorBkg: token('--raised'),
          actorBorder: token('--line-strong'),
          actorTextColor: token('--ink'),
          signalColor: token('--ink-2'),
          signalTextColor: token('--ink-2'),
          labelBoxBkgColor: token('--raised'),
          labelBoxBorderColor: token('--line-strong'),
          labelTextColor: token('--ink'),
          loopTextColor: token('--ink-2'),
          noteBkgColor: token('--question-soft'),
          noteBorderColor: token('--question'),
          noteTextColor: token('--ink'),
        },
      })
      return mermaid
    })
  }
  return mermaidReady
}

type Mermaid = Awaited<ReturnType<typeof loadMermaid>>

async function render(mermaid: Mermaid, id: string, source: string) {
  try {
    return await mermaid.render(id, normalizeMermaid(source))
  } catch (error) {
    const repaired = repairMermaid(source)
    if (!repaired) throw error
    try {
      return await mermaid.render(`${id}-repaired`, repaired)
    } catch {
      throw error
    }
  }
}

/** Drops the grammar's token dump, keeping the line, the excerpt and the caret. */
function readable(message: string): string {
  const lines = message.split('\n')
  const dump = lines.findIndex((line) => line.startsWith('Expecting'))
  return (dump > 0 ? lines.slice(0, dump) : lines).join('\n').trim()
}

export function MermaidDiagram({
  source,
  onFailure,
}: {
  source: string
  onFailure?: () => void
}) {
  const reactId = useId()
  const renderId = `mermaid-${reactId.replace(/[^a-zA-Z0-9]/g, '')}`
  const [svg, setSvg] = useState('')
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false

    loadMermaid()
      .then((mermaid) => render(mermaid, renderId, source))
      .then(({ svg: rendered }) => {
        if (!cancelled) {
          setSvg(rendered)
          setFailure(null)
        }
      })
      .catch((error: unknown) => {
        if (cancelled) return
        setFailure(error instanceof Error ? readable(error.message) : 'diagram failed to render')
        onFailure?.()
      })

    return () => {
      cancelled = true
    }
  }, [source, renderId, onFailure])

  if (failure) {
    return (
      <div className="space-y-2 rounded-lg border border-danger/40 bg-danger-soft/40 p-3">
        <p className="text-xs font-medium text-danger">This diagram could not be rendered.</p>
        <pre className="overflow-x-auto whitespace-pre font-mono text-2xs leading-relaxed text-ink-2">
          {failure}
        </pre>
        <details className="text-2xs text-ink-3">
          <summary className="cursor-pointer select-none hover:text-ink-2">Diagram source</summary>
          <pre className="mt-2 max-h-40 overflow-auto rounded-md border border-line bg-sunken p-2 font-mono text-xs text-ink-2">
            {source}
          </pre>
        </details>
      </div>
    )
  }

  if (!svg) {
    return (
      <div
        className="h-40 animate-pulse rounded-lg bg-sunken"
        role="status"
        aria-label="Rendering diagram"
      />
    )
  }

  return (
    <div
      className="overflow-auto rounded-lg bg-sunken/50 p-3 [&_svg]:mx-auto [&_svg]:h-auto [&_svg]:max-w-full"
      dangerouslySetInnerHTML={{ __html: svg }}
    />
  )
}
