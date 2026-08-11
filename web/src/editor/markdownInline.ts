import { getSchema, type JSONContent } from '@tiptap/core'
import { DOMParser as ProseMirrorParser } from '@tiptap/pm/model'
import MarkdownIt from 'markdown-it'

import { planSchema } from '@/editor/schema'

/**
 * Prose is markdown on the wire — the agent contract says so, and the plan's canonical text form
 * is a markdown document. These two functions are the only place that knows it, so bold, italic,
 * strike, `code` and links round-trip through a plain `text` field with no schema change.
 */
const markdown = new MarkdownIt({ html: false, linkify: false, breaks: false }).disable('image')

const schema = getSchema(planSchema)
const parser = ProseMirrorParser.fromSchema(schema)

/** The inline content of one prose field, ready to drop into a paragraph. */
export function fromMarkdown(text: string): JSONContent[] | undefined {
  if (!text) return undefined

  const body = new DOMParser().parseFromString(
    `<body><p>${markdown.renderInline(text)}</p></body>`,
    'text/html',
  ).body
  // A note may hold blank lines, and collapsing them would rewrite the block on the next save.
  const doc = parser.parse(body, { preserveWhitespace: 'full' }).toJSON() as JSONContent

  return doc.content?.[0]?.content
}

/** Back to the text the domain stores, in the form the agent reads over MCP. */
export function toMarkdown(content: JSONContent[] | undefined): string {
  return merged(content ?? [])
    .map(spanToMarkdown)
    .join('')
}

const WRAPS: Array<[string, string]> = [
  ['bold', '**'],
  ['italic', '*'],
  ['strike', '~~'],
]

function spanToMarkdown(span: JSONContent): string {
  const text = span.text ?? ''
  if (span.type !== 'text' || !text) return ''

  const marks = span.marks ?? []
  // Code excludes every other mark, and nothing inside a backtick run is markdown anyway.
  if (marks.some((mark) => mark.type === 'code')) return '`' + text + '`'

  // "**bold **" is not emphasis in CommonMark, so the padding moves outside the fence.
  const [, lead = '', core = '', trail = ''] = /^(\s*)([\s\S]*?)(\s*)$/.exec(text) ?? []
  if (!core) return text

  let out = escape(core)
  for (const [name, fence] of WRAPS) {
    if (marks.some((mark) => mark.type === name)) out = fence + out + fence
  }
  const link = marks.find((mark) => mark.type === 'link')
  if (link) out = `[${out}](${String(link.attrs?.href ?? '')})`

  return lead + out + trail
}

/** Adjacent spans wearing the same marks are one run, or "**a****b**" comes back out of a save. */
function merged(content: JSONContent[]): JSONContent[] {
  const out: JSONContent[] = []
  for (const span of content) {
    const last = out[out.length - 1]
    if (last && span.type === 'text' && last.type === 'text' && sameMarks(last, span)) {
      last.text = (last.text ?? '') + (span.text ?? '')
      continue
    }
    out.push({ ...span })
  }
  return out
}

function sameMarks(a: JSONContent, b: JSONContent): boolean {
  return JSON.stringify(a.marks ?? []) === JSON.stringify(b.marks ?? [])
}

/**
 * Escaping is not free — every backslash shows up in the plan the agent reads over MCP, and a save
 * that adds one reads as an edit the reviewer never made. So it is spent only where the raw text
 * would genuinely come back as something else: "a * b" keeps its asterisk, "**bold**" typed by hand
 * does not.
 */
function escape(text: string): string {
  return survivesRaw(text) ? text : text.replace(/([\\*_`[])/g, '\\$1').replace(/~~/g, '\\~\\~')
}

const probe = document.createElement('div')

function survivesRaw(text: string): boolean {
  probe.innerHTML = markdown.renderInline(text)
  return probe.children.length === 0 && probe.textContent === text
}
