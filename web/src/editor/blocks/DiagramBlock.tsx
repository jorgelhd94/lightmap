import { TriangleAlert } from 'lucide-react'
import { useEffect, useId, useState } from 'react'

import type { DiagramPayload } from '@/api/types'
import { Highlighted } from '@/editor/highlight'
import { DiagramView } from '@/editor/blocks/DiagramView'
import { mermaidTheme } from '@/editor/mermaidTheme'

let started: Promise<typeof import('mermaid').default> | null = null

/**
 * Loaded on first use rather than with the bundle: mermaid is the heaviest thing in the app and
 * most plans carry no diagram at all. `securityLevel: strict` is what keeps an agent's source
 * from being a way to put markup on the page — the domain already refuses raw HTML and SVG.
 */
function mermaid() {
  started ??= import('mermaid').then(({ default: instance }) => {
    instance.initialize({
      startOnLoad: false,
      securityLevel: 'strict',
      theme: 'base',
      themeVariables: mermaidTheme(),
    })
    return instance
  })
  return started
}

export function DiagramBlock({ payload }: { payload: DiagramPayload }) {
  const id = useId().replace(/:/g, '')
  const [svg, setSvg] = useState<string | null>(null)
  const [failed, setFailed] = useState<string | null>(null)

  useEffect(() => {
    let alive = true
    const target = `d${id}`
    setFailed(null)

    mermaid()
      .then((instance) => instance.render(target, payload.source))
      .then(({ svg: drawn }) => alive && setSvg(drawn))
      .catch((error: unknown) => {
        // A failed render leaves its scratch container behind, and it is visible: mermaid only
        // cleans up after a diagram that drew.
        document.getElementById(`d${target}`)?.remove()
        document.getElementById(target)?.remove()
        if (alive) setFailed(error instanceof Error ? error.message : String(error))
      })

    return () => {
      alive = false
    }
  }, [id, payload.source])

  if (failed !== null) {
    return (
      <section className="my-3.5 overflow-hidden rounded-lg border border-danger/40 bg-sunken">
        <header className="flex items-center gap-2 border-b border-danger/40 px-4 py-2 text-2xs text-danger">
          <TriangleAlert className="size-3.5 shrink-0" aria-hidden />
          {/* The source is shown rather than swallowed: a diagram that will not draw is still the
              agent's statement, and the reviewer is the one who can say it is wrong. */}
          This diagram does not draw — {failed.split('\n')[0]}
        </header>
        <div className="overflow-x-auto px-4 py-3 font-mono text-xs leading-[1.75] text-ink-2">
          <span className="whitespace-pre">
            <Highlighted code={payload.source} language="mermaid" />
          </span>
        </div>
      </section>
    )
  }

  return (
    <figure className="group/diagram relative my-3.5 overflow-hidden rounded-lg border border-line bg-sunken">
      {svg && <DiagramView svg={svg} caption={payload.caption} />}
      <div
        className="lm-diagram flex justify-center overflow-x-auto px-4 py-5"
        // Mermaid returns SVG it has already sanitised under securityLevel: strict.
        dangerouslySetInnerHTML={svg ? { __html: svg } : undefined}
      >
        {svg ? undefined : <span className="py-6 text-2xs text-ink-3">Drawing…</span>}
      </div>
      {payload.caption && (
        <figcaption className="border-t border-line px-4 py-2 text-2xs text-ink-3">
          {payload.caption}
        </figcaption>
      )}
    </figure>
  )
}
