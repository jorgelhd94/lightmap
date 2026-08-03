const cache = new Map<string, string>()

/**
 * Resolves a design token to a plain `#rrggbb` string.
 *
 * Reading the custom property directly is not enough: the accent tokens are
 * `color-mix()` expressions and the ramp is OKLCH, and libraries that do their
 * own colour maths on the value (mermaid via khroma, for one) cannot parse
 * either. Painting the token onto a probe element resolves the mix, and
 * assigning the result to a canvas `fillStyle` normalises it to hex.
 */
export function tokenHex(name: string, fallback = '#000000'): string {
  const cached = cache.get(name)
  if (cached) return cached

  const probe = document.createElement('span')
  probe.style.color = `var(${name})`
  probe.style.display = 'none'
  document.body.appendChild(probe)
  const resolved = getComputedStyle(probe).color
  probe.remove()

  const context = document.createElement('canvas').getContext('2d')
  let hex = fallback
  if (context) {
    context.fillStyle = fallback
    context.fillStyle = resolved
    hex = context.fillStyle as string
  }

  cache.set(name, hex)
  return hex
}
