import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

import { CodeFence } from '@/components/common/CodeFence'
import { cn } from '@/lib/utils'

export function Markdown({
  children,
  className,
  inline = false,
}: {
  children: string
  className?: string
  inline?: boolean
}) {
  return (
    <div className={cn(inline ? 'inline' : 'space-y-2 leading-relaxed', className)}>
      <ReactMarkdown
        remarkPlugins={[[remarkGfm, { singleTilde: false }]]}
        components={{
          p: ({ children }) =>
            inline ? <span>{children}</span> : <p className="leading-relaxed">{children}</p>,
          strong: ({ children }) => <strong className="font-semibold text-ink">{children}</strong>,
          em: ({ children }) => <em className="italic">{children}</em>,
          code: ({ children, className: fence }) => {
            const language = /language-(\w+)/.exec(fence ?? '')?.[1]
            if (language) return <CodeFence code={String(children)} language={language} />
            return (
              <code className="rounded border border-line bg-sunken px-1 py-0.5 font-mono text-[0.85em] text-ink">
                {children}
              </code>
            )
          },
          pre: ({ children }) => (
            <pre className="overflow-auto rounded-md border border-line bg-sunken p-2.5 font-mono text-xs leading-relaxed [&_code]:border-0 [&_code]:bg-transparent [&_code]:p-0">
              {children}
            </pre>
          ),
          a: ({ href, children }) => (
            <a
              href={href}
              target="_blank"
              rel="noreferrer noopener"
              className="text-brand-hi underline decoration-brand/40 underline-offset-2 transition-colors hover:decoration-brand"
            >
              {children}
            </a>
          ),
          ul: ({ children }) => <ul className="list-disc space-y-1 pl-5">{children}</ul>,
          ol: ({ children }) => <ol className="list-decimal space-y-1 pl-5">{children}</ol>,
          li: ({ children }) => <li className="marker:text-ink-3">{children}</li>,
          h1: ({ children }) => <h4 className="font-semibold text-ink">{children}</h4>,
          h2: ({ children }) => <h4 className="font-semibold text-ink">{children}</h4>,
          h3: ({ children }) => <h4 className="font-semibold text-ink">{children}</h4>,
          blockquote: ({ children }) => (
            <blockquote className="border-l-2 border-line pl-3 text-ink-3">{children}</blockquote>
          ),
          table: ({ children }) => (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-xs">{children}</table>
            </div>
          ),
          th: ({ children }) => (
            <th className="border-b border-line px-2 py-1 font-medium text-ink-3">{children}</th>
          ),
          td: ({ children }) => <td className="border-b border-line px-2 py-1">{children}</td>,
          hr: () => <hr className="border-line" />,
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  )
}
