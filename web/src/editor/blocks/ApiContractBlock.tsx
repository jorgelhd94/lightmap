import { ChevronDown, ChevronRight, Lock } from 'lucide-react'
import { useState } from 'react'

import type { ApiContractPayload, ApiParameter, ApiResponse } from '@/api/types'
import { JsonTree } from '@/editor/blocks/JsonTree'
import { methodTone, statusTone } from '@/lib/contract'
import { cn } from '@/lib/utils'

const PILL = 'shrink-0 rounded px-1.5 py-0.5 font-mono text-2xs font-semibold'
const LABEL = 'text-2xs uppercase tracking-wider text-ink-3'
const CELL = 'px-3 py-2 text-left align-top'

function Example({ source }: { source: string }) {
  return (
    <div className="mt-2 overflow-hidden rounded-md border border-line bg-canvas">
      <div className={cn(LABEL, 'border-b border-line px-3 py-1.5')}>JSON</div>
      <div className="overflow-x-auto px-3 py-2 font-mono text-xs leading-[1.7]">
        <JsonTree source={source} />
      </div>
    </div>
  )
}

function Parameters({ parameters }: { parameters: ApiParameter[] }) {
  return (
    <div className="overflow-hidden rounded-md border border-line">
      <table className="w-full border-collapse">
        <thead>
          <tr className="border-b border-line">
            {['Name', 'In', 'Type', 'Required', 'Description'].map((head) => (
              <th key={head} className={cn(CELL, LABEL, 'font-normal')}>
                {head}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {parameters.map((parameter, index) => (
            <tr key={index} className="border-b border-line last:border-0">
              <td className={cn(CELL, 'font-mono text-xs font-semibold text-ink')}>{parameter.name}</td>
              <td className={CELL}>
                <span className={cn(PILL, 'bg-success-soft text-success')}>{parameter.in ?? 'body'}</span>
              </td>
              <td className={cn(CELL, 'font-mono text-xs text-ink-3')}>{parameter.type || '—'}</td>
              <td className={cn(CELL, 'text-xs', parameter.required ? 'text-danger' : 'text-ink-3')}>
                {parameter.required ? 'required' : 'optional'}
              </td>
              <td className={cn(CELL, 'text-xs text-ink-2')}>{parameter.description || '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Response({ response }: { response: ApiResponse }) {
  return (
    <div className="rounded-md border border-line p-3">
      <div className="flex items-center gap-2.5">
        <span className={cn(PILL, statusTone(response.status))}>{response.status}</span>
        <span className="min-w-0 text-doc text-ink-2">{response.description}</span>
      </div>
      {response.example && <Example source={response.example} />}
    </div>
  )
}

/** An endpoint: what it takes, what it answers, and whether it needs a token. */
export function ApiContractBlock({ payload }: { payload: ApiContractPayload }) {
  // Closed to begin with: a plan usually carries several endpoints, and the header line already
  // says which one this is. Opening one is asking about it.
  const [open, setOpen] = useState(false)
  const parameters = payload.parameters ?? []
  const responses = payload.responses ?? []

  return (
    <section className="my-3.5 rounded-lg border border-line bg-sunken">
      <header className="flex items-start gap-2.5 px-4 py-3">
        <button
          type="button"
          aria-label={open ? 'Collapse endpoint' : 'Expand endpoint'}
          onClick={() => setOpen((was) => !was)}
          className="grid size-5 shrink-0 place-items-center text-ink-3 hover:text-ink-2"
        >
          {open ? <ChevronDown className="size-4" aria-hidden /> : <ChevronRight className="size-4" aria-hidden />}
        </button>

        <span className={cn(PILL, 'shrink-0 px-2 py-1', methodTone(payload.method))}>{payload.method}</span>

        <div className="flex min-w-0 flex-1 flex-col gap-1">
          {/* Real routes run long, and the tail is what identifies them — so it wraps rather than
              truncating, which would spend the ellipsis on the only distinguishing part. */}
          <span className="font-mono text-doc font-semibold leading-snug text-ink [overflow-wrap:anywhere]">
            {payload.route}
          </span>
          {payload.summary && <span className="text-doc text-ink-3">{payload.summary}</span>}
        </div>

        {payload.status && <span className={cn(PILL, 'shrink-0', statusTone(payload.status))}>{payload.status}</span>}
        {payload.auth && <Lock className="mt-1 size-3.5 shrink-0 text-ink-3" aria-label="Requires auth" />}
      </header>

      {open && (
        <div className="flex flex-col gap-4 px-4 pb-4">
          {payload.auth && (
            <div className="flex items-center gap-2 text-doc text-ink-2">
              <Lock className="size-3.5 shrink-0 text-ink-3" aria-hidden />
              <span className="font-semibold text-ink">Auth:</span> Bearer token
            </div>
          )}

          {parameters.length > 0 && (
            <div className="flex flex-col gap-2">
              <span className={LABEL}>Parameters</span>
              <Parameters parameters={parameters} />
            </div>
          )}

          {payload.request && (
            <div className="flex flex-col gap-2">
              <span className={LABEL}>Request</span>
              <Example source={payload.request} />
            </div>
          )}

          {responses.length > 0 && (
            <div className="flex flex-col gap-2">
              <span className={LABEL}>Responses</span>
              {responses.map((response, index) => (
                <Response key={index} response={response} />
              ))}
            </div>
          )}

          {payload.response && responses.every((r) => !r.example) && (
            <div className="flex flex-col gap-2">
              <span className={LABEL}>Response</span>
              <Example source={payload.response} />
            </div>
          )}
        </div>
      )}
    </section>
  )
}
