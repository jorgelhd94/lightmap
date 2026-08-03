import { Lock } from 'lucide-react'

import type { ApiContractPayload, ApiResponse } from '@/api/types'
import { Markdown } from '@/components/common/Markdown'
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion'
import { cn } from '@/lib/utils'

const METHOD_TONES: Record<string, string> = {
  GET: 'border-success/30 bg-success-soft text-success',
  POST: 'border-brand/30 bg-brand-soft text-brand-hi',
  PUT: 'border-question/30 bg-question-soft text-question',
  PATCH: 'border-question/30 bg-question-soft text-question',
  DELETE: 'border-danger/30 bg-danger-soft text-danger',
}

function statusTone(status: string): string {
  if (status.startsWith('2')) return 'bg-success-soft text-success'
  if (status.startsWith('4')) return 'bg-question-soft text-question'
  if (status.startsWith('5')) return 'bg-danger-soft text-danger'
  return 'bg-raised text-ink-2'
}

function SectionLabel({ children }: { children: string }) {
  return (
    <p className="mb-1.5 text-2xs font-medium uppercase tracking-wider text-ink-3">{children}</p>
  )
}

export function ApiContractBlock({ payload }: { payload: ApiContractPayload }) {
  const hasDetail =
    (payload.parameters?.length ?? 0) > 0 ||
    (payload.responses?.length ?? 0) > 0 ||
    Boolean(payload.request || payload.response)

  const summary = (
    <>
      <span
        className={cn(
          'shrink-0 rounded border px-1.5 py-0.5 font-mono text-2xs font-semibold',
          METHOD_TONES[payload.method] ?? 'border-line bg-raised text-ink-2',
        )}
      >
        {payload.method}
      </span>
      {payload.summary && (
        <span className="min-w-0 truncate text-sm text-ink-2">{payload.summary}</span>
      )}
      <span className="ml-auto flex shrink-0 items-center gap-2">
        {payload.status && (
          <span
            className={cn('rounded px-1.5 py-0.5 font-mono text-2xs', statusTone(payload.status))}
          >
            {payload.status}
          </span>
        )}
        {payload.auth && (
          <Lock className="size-3.5 text-ink-3" aria-label="requires authentication" />
        )}
      </span>
    </>
  )

  if (!hasDetail) {
    return <div className="flex items-center gap-2">{summary}</div>
  }

  return (
    <Accordion type="single" collapsible>
      <AccordionItem value="endpoint" className="border-b-0">
        <AccordionTrigger className="gap-2 py-0 hover:no-underline">{summary}</AccordionTrigger>
        <AccordionContent className="space-y-4 pb-0 pt-3">
          {payload.parameters && payload.parameters.length > 0 && (
            <section>
              <SectionLabel>Parameters</SectionLabel>
              <div className="overflow-x-auto rounded-lg border border-line bg-sunken">
                <table className="w-full border-collapse text-left text-xs">
                  <thead>
                    <tr className="text-2xs uppercase tracking-wider text-ink-3">
                      <th className="py-1.5 pl-3 pr-3 font-medium">Name</th>
                      <th className="py-1.5 pr-3 font-medium">In</th>
                      <th className="py-1.5 pr-3 font-medium">Type</th>
                      <th className="py-1.5 pr-3 font-medium">Required</th>
                      <th className="py-1.5 pr-3 font-medium">Description</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-line border-t border-line">
                    {payload.parameters.map((parameter) => (
                      <tr key={parameter.name}>
                        <td className="py-1.5 pl-3 pr-3 font-mono text-ink">{parameter.name}</td>
                        <td className="py-1.5 pr-3">
                          <span className="rounded bg-raised px-1.5 py-0.5 font-mono text-2xs text-ink-2">
                            {parameter.in ?? 'body'}
                          </span>
                        </td>
                        <td className="py-1.5 pr-3 font-mono text-ink-3">{parameter.type ?? ''}</td>
                        <td className="py-1.5 pr-3">
                          {parameter.required ? (
                            <span className="text-danger">required</span>
                          ) : (
                            <span className="text-ink-3">optional</span>
                          )}
                        </td>
                        <td className="py-1.5 pr-3 text-ink-2">{parameter.description ?? ''}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}

          {payload.responses && payload.responses.length > 0 && (
            <section>
              <SectionLabel>Responses</SectionLabel>
              <div className="space-y-2">
                {payload.responses.map((response) => (
                  <ResponseRow key={response.status} response={response} />
                ))}
              </div>
            </section>
          )}

          {payload.request && (
            <p className="text-xs text-ink-2">
              <span className="font-medium text-ink-3">Request:</span> {payload.request}
            </p>
          )}
          {payload.response && <Markdown className="text-xs text-ink-2">{payload.response}</Markdown>}
        </AccordionContent>
      </AccordionItem>
    </Accordion>
  )
}

function ResponseRow({ response }: { response: ApiResponse }) {
  return (
    <div className="overflow-hidden rounded-lg border border-line bg-sunken">
      <div className="flex items-center gap-2 px-2.5 py-1.5">
        <span
          className={cn('rounded px-1.5 py-0.5 font-mono text-2xs', statusTone(response.status))}
        >
          {response.status}
        </span>
        <span className="text-xs text-ink-2">{response.description ?? ''}</span>
      </div>
      {response.example && (
        <pre className="max-h-48 overflow-auto border-t border-line bg-canvas px-2.5 py-2 font-mono text-xs leading-relaxed text-ink-2">
          {response.example}
        </pre>
      )}
    </div>
  )
}
