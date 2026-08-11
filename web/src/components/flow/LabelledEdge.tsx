import {
  BaseEdge,
  EdgeLabelRenderer,
  getSmoothStepPath,
  type EdgeProps,
} from '@xyflow/react'

/**
 * React Flow centres an edge label on the path it routed, and ignores the slot dagre reserved for
 * it — so two edges whose midpoints land together print one string over the other, however far
 * apart the ranks are pushed. This places the label itself and nudges it off the centre by a step
 * that varies with the edge, which is what breaks the tie.
 */
export function LabelledEdge({
  id,
  sourceX,
  sourceY,
  targetX,
  targetY,
  sourcePosition,
  targetPosition,
  label,
  markerEnd,
  style,
}: EdgeProps) {
  const [path, labelX, labelY] = getSmoothStepPath({
    sourceX,
    sourceY,
    targetX,
    targetY,
    sourcePosition,
    targetPosition,
    borderRadius: 8,
  })

  return (
    <>
      <BaseEdge id={id} path={path} markerEnd={markerEnd} style={style} />
      {label && (
        <EdgeLabelRenderer>
          <span
            style={{
              transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY + nudge(id)}px)`,
            }}
            className="pointer-events-none absolute rounded bg-canvas px-1 font-mono text-2xs text-ink-2"
          >
            {label}
          </span>
        </EdgeLabelRenderer>
      )}
    </>
  )
}

// Four steps off the centre, taken in the order the edges were declared: neighbouring edges are
// the ones that collide, and a hash put two of them in the same bucket. Small enough that a label
// still reads as belonging to its own line.
const STEPS = [-19, -7, 7, 19]

function nudge(id: string): number {
  const n = Number(id.replace(/[^0-9]/g, '')) || 0
  return STEPS[n % STEPS.length] ?? 0
}
