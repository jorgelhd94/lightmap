/** What index.html declares on <html>. */
export const DOCUMENT_LANGUAGE = 'en'

export function languageOverride(tag: string): string | undefined {
  const normalized = tag.trim().toLowerCase()
  return normalized && normalized !== DOCUMENT_LANGUAGE ? normalized : undefined
}
