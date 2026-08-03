import { useEffect, useRef, useState } from 'react'

declare global {
  interface Window {
    EXCALIDRAW_ASSET_PATH?: string | string[]
  }
}

type Excalidraw = typeof import('@excalidraw/excalidraw')
type MermaidToExcalidraw = typeof import('@excalidraw/mermaid-to-excalidraw')

// Excalidraw is far heavier than mermaid, so it loads only when a reviewer
// actually asks for the sketch rendering, and only once per session.
let toolkit: Promise<[Excalidraw, MermaidToExcalidraw]> | null = null

function loadToolkit() {
  if (!toolkit) {
    // Without this the handwriting fonts are fetched from a CDN at export time;
    // the server runs on a private network, so they are served from the binary.
    window.EXCALIDRAW_ASSET_PATH = `${window.location.origin}/`
    toolkit = Promise.all([
      import('@excalidraw/excalidraw'),
      import('@excalidraw/mermaid-to-excalidraw'),
    ])
  }
  return toolkit
}

/**
 * Renders the same validated Mermaid source as a hand-drawn diagram.
 *
 * The stored payload never changes: Excalidraw is a renderer here, not an
 * authoring format, which keeps the "nothing the agent writes is executed" rule
 * intact — the input is still Mermaid syntax that the domain has validated.
 */
export function SketchDiagram({
  source,
  onFailure,
}: {
  source: string
  onFailure: () => void
}) {
  const host = useRef<HTMLDivElement>(null)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    let cancelled = false

    const render = async () => {
      const [excalidraw, mermaid] = await loadToolkit()
      const { elements, files } = await mermaid.parseMermaidToExcalidraw(source)
      const svg = await excalidraw.exportToSvg({
        elements: excalidraw.convertToExcalidrawElements(elements),
        files: files ?? null,
        appState: {
          exportBackground: false,
          exportWithDarkMode: true,
          viewBackgroundColor: 'transparent',
        },
        exportPadding: 16,
      })

      if (cancelled || !host.current) return

      svg.removeAttribute('width')
      svg.removeAttribute('height')
      svg.style.maxWidth = '100%'
      svg.style.height = 'auto'
      host.current.replaceChildren(svg)
      setReady(true)
    }

    void render().catch(() => {
      if (!cancelled) onFailure()
    })

    return () => {
      cancelled = true
    }
  }, [source, onFailure])

  return (
    <>
      {!ready && (
        <div
          className="h-40 animate-pulse rounded-lg bg-sunken"
          role="status"
          aria-label="Rendering diagram"
        />
      )}
      <div ref={host} className={ready ? 'overflow-auto' : 'hidden'} />
    </>
  )
}
