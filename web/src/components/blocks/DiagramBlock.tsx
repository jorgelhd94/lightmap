import { useCallback, useEffect, useState } from 'react'

import type { DiagramPayload } from '@/api/types'
import { useDiagramStyle } from '@/components/blocks/DiagramStyleToggle'
import { MermaidDiagram } from '@/components/blocks/MermaidDiagram'
import { SketchDiagram } from '@/components/blocks/SketchDiagram'

export function DiagramBlock({ payload }: { payload: DiagramPayload }) {
  const [style] = useDiagramStyle()
  const [sketchFailed, setSketchFailed] = useState(false)
  const [crispFailed, setCrispFailed] = useState(false)

  useEffect(() => {
    setSketchFailed(false)
    setCrispFailed(false)
  }, [payload.source, style])

  const onSketchFailure = useCallback(() => setSketchFailed(true), [])
  const onCrispFailure = useCallback(() => setCrispFailed(true), [])

  return (
    <figure className="space-y-2">
      {style === 'sketch' && !sketchFailed ? (
        <SketchDiagram source={payload.source} onFailure={onSketchFailure} />
      ) : (
        <MermaidDiagram source={payload.source} onFailure={onCrispFailure} />
      )}

      {sketchFailed && !crispFailed && style === 'sketch' && (
        <p className="text-2xs text-ink-3">
          The hand-drawn renderer could not handle this diagram, so it is shown crisp.
        </p>
      )}

      {payload.caption && (
        <figcaption className="text-xs text-ink-3">{payload.caption}</figcaption>
      )}
    </figure>
  )
}
