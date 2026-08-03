import { useEffect, useId, useState } from 'react'

import { tokenHex } from '@/lib/color'

// mermaid is heavy, so it loads only for plans that actually contain a diagram.
let mermaidReady: Promise<typeof import('mermaid').default> | null = null

/** Reads a design token so the diagram theme cannot drift from the app theme. */
const token = tokenHex

function loadMermaid() {
  if (!mermaidReady) {
    mermaidReady = import('mermaid').then(({ default: mermaid }) => {
      mermaid.initialize({
        startOnLoad: false,
        // strict disables HTML labels and click handlers: the agent supplies
        // diagram syntax, never markup that could execute.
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

export function MermaidDiagram({ source }: { source: string }) {
  const reactId = useId()
  const renderId = `mermaid-${reactId.replace(/[^a-zA-Z0-9]/g, '')}`
  const [svg, setSvg] = useState('')
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false

    loadMermaid()
      .then((mermaid) => mermaid.render(renderId, source))
      .then(({ svg: rendered }) => {
        if (!cancelled) {
          setSvg(rendered)
          setFailure(null)
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setFailure(error instanceof Error ? error.message : 'diagram failed to render')
        }
      })

    return () => {
      cancelled = true
    }
  }, [source, renderId])

  if (failure) {
    return (
      <div className="space-y-2">
        <p className="text-xs text-danger">This diagram could not be rendered.</p>
        <pre className="max-h-40 overflow-auto rounded-md border border-line bg-sunken p-2 font-mono text-xs text-ink-2">
          {source}
        </pre>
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
