import type { ReactNode } from 'react'
import { common, createLowlight } from 'lowlight'

const lowlight = createLowlight(common)

/** highlight.js names the tokens; document.css maps those names onto this theme's accents. */
export function Highlighted({ code, language }: { code: string; language?: string }) {
  const grammar = language && lowlight.registered(language) ? language : null
  if (!grammar) return <>{code}</>

  return <>{lowlight.highlight(grammar, code).children.map(toReact)}</>
}

interface HastNode {
  type: string
  value?: string
  tagName?: string
  properties?: { className?: string[] }
  children?: HastNode[]
}

function toReact(node: HastNode, key: number): ReactNode {
  if (node.type === 'text') return node.value
  if (node.type !== 'element') return null
  return (
    <span key={key} className={(node.properties?.className ?? []).join(' ')}>
      {(node.children ?? []).map(toReact)}
    </span>
  )
}

const BY_EXTENSION: Record<string, string> = {
  go: 'go',
  ts: 'typescript',
  tsx: 'typescript',
  js: 'javascript',
  jsx: 'javascript',
  py: 'python',
  rs: 'rust',
  java: 'java',
  rb: 'ruby',
  php: 'php',
  cs: 'csharp',
  c: 'c',
  h: 'c',
  cpp: 'cpp',
  kt: 'kotlin',
  swift: 'swift',
  sql: 'sql',
  json: 'json',
  yaml: 'yaml',
  yml: 'yaml',
  css: 'css',
  scss: 'scss',
  html: 'xml',
  xml: 'xml',
  sh: 'bash',
  md: 'markdown',
}

/** A diff carries a filename rather than a language, and the extension is the only hint there is. */
export function languageOf(filename: string): string | undefined {
  const extension = filename.split('.').pop()?.toLowerCase() ?? ''
  return BY_EXTENSION[extension]
}
