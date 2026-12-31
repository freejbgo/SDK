/** Keep in sync with control/internal/sessionurl/sessionurl.go */

/** Non-empty values without a scheme get https:// so PUT /v1/operator/settings passes validation. */
export function normalizeOptionalHttpUrl(raw: string): string {
  const s = raw.trim()
  if (!s) {
    return ''
  }
  if (/^https?:\/\//i.test(s)) {
    return s
  }
  return `https://${s}`
}

export function apiHostFromConsolePublicUrl(consoleRaw: string): string {
  const raw = consoleRaw.trim()
  if (!raw) {
    throw new Error('empty')
  }
  const u = new URL(raw.includes('://') ? raw : `https://${raw}`)
  const host = u.hostname.toLowerCase()
  if (!host || /^\d+\.\d+\.\d+\.\d+$/.test(host)) {
    throw new Error('ip_or_empty')
  }
  const parts = host.split('.').filter(Boolean)
  if (parts.length < 2) {
    throw new Error('short')
  }
  const mainDomain = `${parts[parts.length - 2]}.${parts[parts.length - 1]}`
  return `api.${mainDomain}`
}

export function sessionUrlFromConsolePublicUrl(consoleRaw: string): string {
  return `https://${apiHostFromConsolePublicUrl(consoleRaw)}/v1/session`
}