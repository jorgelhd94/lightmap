import { decodeHtmlEntities, type JSONContent } from '@tiptap/core'
import { Bold } from '@tiptap/extension-bold'
import { Code } from '@tiptap/extension-code'
import { Italic } from '@tiptap/extension-italic'
import { Link } from '@tiptap/extension-link'
import { Strike } from '@tiptap/extension-strike'
import { MarkdownManager } from '@tiptap/markdown'

/** The marks a prose block may carry: the editor and the markdown manager register the same list. */
export const inlineMarks = [
  Bold,
  Italic,
  Code,
  Strike,
  Link.configure({ openOnClick: false, autolink: false }),
]

const manager = new MarkdownManager({ extensions: inlineMarks })

/** The markdown stored in `payload.text` as the inline content of one `inline*` node. */
export function markdownToInline(text: string): JSONContent[] {
  if (!text) return []
  const blocks = manager.parse(text).content ?? []
  const only = blocks.length === 1 ? blocks[0] : undefined
  // Only a single paragraph has an inline form; a list or a fence would lose its markers.
  if (!only || only.type !== 'paragraph') return [{ type: 'text', text }]
  return only.content ?? []
}

/** The inline content back to the markdown the server stores. */
export function inlineToMarkdown(content: JSONContent[]): string {
  if (content.length === 0) return ''
  // renderNodes, not serialize: serialize() wants a paragraph renderer and no Paragraph is registered.
  const markdown = manager.renderNodes(content, { type: 'paragraph' })
  // The serializer HTML-encodes < > & outside code; the field holds markdown, not HTML.
  return decodeHtmlEntities(markdown)
}

/** True when two inline runs match, so an untouched block can be written back verbatim. */
export function sameInline(a: JSONContent[], b: JSONContent[]): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}
