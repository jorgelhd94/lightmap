/** One rendered export: the PNG plus the numbers the dialog states about it. */
export interface BlockImage {
  blob: Blob
  /** Object URL for the preview; whoever holds the image revokes it. */
  url: string
  width: number
  height: number
}

/** Breathing room around the card, in CSS pixels, so the export reads as a framed capture. */
const MARGIN = 24

// The @fontsource subsets are fetched and inlined once; they cannot change mid-session.
let fonts: Promise<string> | null = null

/** Draws a block's DOM node into a PNG at `scale`×, framed on the plan's own background. */
export async function renderBlockImage(card: HTMLElement, scale: number): Promise<BlockImage> {
  // Loaded on first use, the way mermaid is: exporting is rare and the bundle should not carry it.
  const { getFontEmbedCSS, toCanvas } = await import('html-to-image')

  fonts ??= getFontEmbedCSS(card).catch((error) => {
    fonts = null
    throw error
  })

  const shot = await toCanvas(card, {
    pixelRatio: scale,
    fontEmbedCSS: await fonts,
    // The card's margin belongs to the document around it, not to the capture.
    style: { margin: '0' },
  })

  const margin = MARGIN * scale
  const framed = document.createElement('canvas')
  framed.width = shot.width + margin * 2
  framed.height = shot.height + margin * 2

  const ctx = framed.getContext('2d')
  if (!ctx) throw new Error('Could not draw the image')
  // The browser rasterises the OKLCH token itself, so no second spelling of the colour exists.
  ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue('--canvas').trim()
  ctx.fillRect(0, 0, framed.width, framed.height)
  ctx.drawImage(shot, margin, margin)

  const blob = await new Promise<Blob>((resolve, reject) =>
    framed.toBlob((out) => (out ? resolve(out) : reject(new Error('Could not encode the PNG'))), 'image/png'),
  )
  return { blob, url: URL.createObjectURL(blob), width: framed.width, height: framed.height }
}

export function downloadImage(image: BlockImage, filename: string) {
  const link = document.createElement('a')
  link.href = image.url
  link.download = filename
  link.click()
}

export async function copyImage(image: BlockImage) {
  if (typeof ClipboardItem === 'undefined' || !navigator.clipboard?.write) {
    throw new Error('This browser cannot put images on the clipboard')
  }
  await navigator.clipboard.write([new ClipboardItem({ 'image/png': image.blob })])
}

/** `POST /api/v1/users/{id}` becomes `post-api-v1-users-id.png`. */
export function imageFilename(label: string): string {
  const slug = label
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 64)
  return `${slug.replace(/-+$/, '') || 'block'}.png`
}
