import { Highlight } from 'prism-react-renderer'

import type { CodePayload } from '@/api/types'
import { codeTheme, prismLanguage } from '@/lib/codeTheme'
import { cn } from '@/lib/utils'

export function CodeBlock({ payload }: { payload: CodePayload }) {
  const notesByLine = new Map<number, string>()
  for (const annotation of payload.annotations ?? []) {
    notesByLine.set(annotation.line, annotation.note)
  }

  return (
    <div className="-m-3 max-h-96 overflow-auto">
      <Highlight
        code={payload.content.replace(/\n$/, '')}
        language={prismLanguage(payload.language)}
        theme={codeTheme}
      >
        {({ tokens, getLineProps, getTokenProps }) => (
          <table className="w-full border-collapse font-mono text-xs leading-[1.6]">
            <tbody>
              {tokens.map((line, index) => {
                const lineNumber = index + 1
                const note = notesByLine.get(lineNumber)
                return (
                  <tr key={lineNumber} className={cn(note && 'bg-brand-soft/50')}>
                    <td className="w-10 select-none py-px pr-2 text-right align-top text-ink-3/70">
                      {lineNumber}
                    </td>
                    <td
                      {...getLineProps({ line })}
                      className="whitespace-pre-wrap break-all py-px pr-3 align-top"
                    >
                      {line.map((token, key) => (
                        <span key={key} {...getTokenProps({ token })} />
                      ))}
                      {note && (
                        <span className="ml-2 rounded border border-brand/25 bg-brand-soft px-1.5 py-0.5 font-sans text-2xs text-brand-hi">
                          {note}
                        </span>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        )}
      </Highlight>
    </div>
  )
}
