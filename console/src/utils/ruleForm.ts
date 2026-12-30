/** Split "host" or "host:port" (not bracketed IPv6) for rule create forms. */
export function parseOriginHostInput(raw: string): { host: string; port?: number } {
  const s = raw.trim()
  if (!s || s.startsWith('[')) {
    return { host: s }
  }
  const colonCount = (s.match(/:/g) ?? []).length
  if (colonCount !== 1) {
    return { host: s }
  }
  const idx = s.lastIndexOf(':')
  const host = s.slice(0, idx).trim()
  const portStr = s.slice(idx + 1).trim()
  if (!host || !/^\d+$/.test(portStr)) {
    return { host: s }
  }
  const port = Number(portStr)
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    return { host: s }
  }
  return { host, port }
}

export function coerceRulePort(n: number): number {
  if (!Number.isFinite(n)) {
    return 0
  }
  return Math.trunc(n)
}