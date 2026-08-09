import { useMatch } from 'react-router-dom'

import { useFlow, useFlows, useProcess } from '@/api/queries'
import type { FlowSummary } from '@/api/types'

export interface ProcessIndex {
  id: string
  name: string
  flows: FlowSummary[]
  /** Which entry of the index is on screen: the lifecycle, or one of its flows. */
  active: 'lifecycle' | string | null
}

/**
 * What the sidebar shows while you are inside a lifecycle: the state machine and every path that
 * belongs to it, so moving between them is a click rather than a trip back to a list. A flow read
 * on its own is a page; a flow read as one of four is documentation.
 *
 * It resolves from the process itself rather than from the project in the address bar. Opening a
 * flow by URL says nothing about which project is selected, and an index that quietly comes back
 * empty because of that is worse than no index.
 */
export function useCurrentProcess(): ProcessIndex | null {
  const onProcess = useMatch('/processes/:processId')
  const onFlow = useMatch('/flows/:flowId')

  const flowId = onFlow?.params.flowId ?? ''
  const { data: flow } = useFlow(flowId)

  const processId = onProcess?.params.processId ?? flow?.processId ?? ''
  const { data: process } = useProcess(processId)
  const { data: flows } = useFlows(process?.projectId ?? '')

  if (!process) return null

  return {
    id: process.id,
    name: process.name,
    flows: (flows ?? []).filter((f) => f.processId === process.id),
    active: onProcess ? 'lifecycle' : flowId,
  }
}
