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
