const cache = new Map<string, string>()

export function tokenHex(name: string, fallback = '#000000'): string {
  const cached = cache.get(name)
  if (cached) return cached

  const probe = document.createElement('span')
  probe.style.color = `var(${name})`
  probe.style.display = 'none'
  document.body.appendChild(probe)
  const resolved = getComputedStyle(probe).color
  probe.remove()

  const hex = rasterize(resolved) ?? fallback
  cache.set(name, hex)
  return hex
}

// Canvas serialises CSS Color 4 back unchanged, so an oklch token has to be rasterised to reach sRGB.
function rasterize(color: string): string | null {
  const canvas = document.createElement('canvas')
  canvas.width = 1
  canvas.height = 1

  const context = canvas.getContext('2d', { willReadFrequently: true })
  if (!context) return null

  context.fillStyle = color
  context.fillRect(0, 0, 1, 1)
  const [r, g, b] = context.getImageData(0, 0, 1, 1).data

  return `#${[r, g, b].map((channel) => (channel ?? 0).toString(16).padStart(2, '0')).join('')}`
}
