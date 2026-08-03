/** What index.html declares on <html>. */
export const DOCUMENT_LANGUAGE = 'en'

/**
 * The tag to put on a plan's `lang`, or undefined when it matches the document.
 *
 * Setting `lang="en"` inside a page that already declares it says nothing; the
 * attribute earns its place only when the subtree really is another language.
 * The badge keys off the same call, so the two never disagree.
 */
export function languageOverride(tag: string): string | undefined {
  const normalized = tag.trim().toLowerCase()
  return normalized && normalized !== DOCUMENT_LANGUAGE ? normalized : undefined
}
