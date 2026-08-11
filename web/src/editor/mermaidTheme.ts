/**
 * Mermaid does its own colour maths (through khroma), and it only understands hex — so the theme
 * is read off the OKLCH tokens at runtime rather than duplicated as a second palette that would
 * drift the first time index.css changes.
 */
let cache: Record<string, string> | null = null

/**
 * Painted and read back a pixel at a time, not through `fillStyle`: Chrome keeps an `oklch()`
 * string as it was given, and khroma answers "Unsupported color format" to anything but hex.
 */
function toHex(value: string): string {
  const ctx = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
  if (!ctx) return '#000000'

  ctx.fillStyle = value
  ctx.fillRect(0, 0, 1, 1)
  const [r = 0, g = 0, b = 0] = ctx.getImageData(0, 0, 1, 1).data
  return '#' + [r, g, b].map((channel) => channel.toString(16).padStart(2, '0')).join('')
}

const token = (name: string) =>
  toHex(getComputedStyle(document.documentElement).getPropertyValue(name).trim())

export function mermaidTheme(): Record<string, string> {
  if (cache) return cache

  const canvas = token('--canvas')
  const surface = token('--surface')
  const line = token('--line-strong')
  const ink = token('--ink')
  const ink2 = token('--ink-2')
  const brand = token('--brand')

  cache = {
    background: canvas,
    primaryColor: token('--brand-soft'),
    primaryTextColor: ink,
    primaryBorderColor: brand,
    secondaryColor: token('--contract-soft'),
    secondaryTextColor: ink,
    secondaryBorderColor: token('--contract'),
    tertiaryColor: surface,
    tertiaryTextColor: ink2,
    tertiaryBorderColor: line,
    lineColor: line,
    textColor: ink,
    mainBkg: surface,
    nodeBorder: line,
    nodeTextColor: ink,
    clusterBkg: canvas,
    clusterBorder: line,
    edgeLabelBackground: canvas,
    labelBackground: canvas,
    labelBoxBkgColor: surface,
    labelBoxBorderColor: line,
    labelTextColor: ink,
    actorBkg: surface,
    actorBorder: line,
    actorTextColor: ink,
    signalColor: ink2,
    signalTextColor: ink2,
    noteBkgColor: token('--question-soft'),
    noteTextColor: ink,
    noteBorderColor: token('--question'),
    altBackground: canvas,
    errorBkgColor: token('--danger-soft'),
    errorTextColor: token('--danger'),
    fontFamily: getComputedStyle(document.documentElement).getPropertyValue('--font-sans').trim(),
  }
  return cache
}
