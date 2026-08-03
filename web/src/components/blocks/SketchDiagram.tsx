import { useEffect, useRef, useState } from 'react'

import { normalizeMermaid, repairMermaid } from '@/lib/mermaid'

declare global {
  interface Window {
    EXCALIDRAW_ASSET_PATH?: string | string[]
  }
}

type Excalidraw = typeof import('@excalidraw/excalidraw')
type MermaidToExcalidraw = typeof import('@excalidraw/mermaid-to-excalidraw')

let toolkit: Promise<[Excalidraw, MermaidToExcalidraw]> | null = null

function loadToolkit() {
  if (!toolkit) {
    // Without this the handwriting fonts are fetched from a CDN at export time.
    window.EXCALIDRAW_ASSET_PATH = `${window.location.origin}/`
    toolkit = Promise.all([
      import('@excalidraw/excalidraw'),
      import('@excalidraw/mermaid-to-excalidraw'),
    ])
  }
  return toolkit
}

async function parse(mermaid: MermaidToExcalidraw, source: string) {
  try {
    return await mermaid.parseMermaidToExcalidraw(normalizeMermaid(source))
  } catch (error) {
    const repaired = repairMermaid(source)
    if (!repaired) throw error
    return mermaid.parseMermaidToExcalidraw(repaired)
  }
}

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
      const { elements, files } = await parse(mermaid, source)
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
