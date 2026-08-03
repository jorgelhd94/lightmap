import { Prism, type PrismTheme } from 'prism-react-renderer'

/** Prism takes inline styles, so the tokens go in as var() rather than as duplicated hex. */
export const codeTheme: PrismTheme = {
  plain: { color: 'var(--ink)' },
  styles: [
    { types: ['comment', 'prolog', 'doctype', 'cdata'], style: { color: 'var(--ink-3)' } },
    { types: ['punctuation'], style: { color: 'var(--ink-2)' } },
    { types: ['keyword', 'atrule', 'important'], style: { color: 'var(--brand-hi)' } },
    { types: ['string', 'char', 'attr-value', 'regex'], style: { color: 'var(--success)' } },
    { types: ['number', 'boolean', 'constant', 'symbol'], style: { color: 'var(--contract)' } },
    { types: ['function', 'class-name', 'builtin'], style: { color: 'var(--flow)' } },
    { types: ['operator', 'entity', 'url'], style: { color: 'var(--question)' } },
    { types: ['variable', 'attr-name', 'property', 'tag'], style: { color: 'var(--ink)' } },
    { types: ['deleted'], style: { color: 'var(--danger)' } },
    { types: ['inserted'], style: { color: 'var(--success)' } },
    { types: ['namespace'], style: { opacity: 0.7 } },
  ],
}

const ALIASES: Record<string, string> = {
  golang: 'go',
  ts: 'typescript',
  js: 'javascript',
  sh: 'bash',
  shell: 'bash',
  yml: 'yaml',
  postgres: 'sql',
  psql: 'sql',
  html: 'markup',
  xml: 'markup',
}

/** Prism throws on a grammar it never bundled, so anything unknown degrades to plain text. */
export function prismLanguage(language: string | undefined): string {
  const name = (language ?? '').trim().toLowerCase()
  const resolved = ALIASES[name] ?? name
  return resolved in Prism.languages ? resolved : 'text'
}
