import assert from 'node:assert/strict'

/** Keep in sync with src/sdkSessionUrl.ts and control/internal/sessionurl/sessionurl.go */
function sessionUrlFromConsolePublicUrl(consoleRaw) {
  const raw = consoleRaw.trim()
  if (!raw) throw new Error('empty')
  const u = new URL(raw.includes('://') ? raw : `https://${raw}`)
  const host = u.hostname.toLowerCase()
  if (!host || /^\d+\.\d+\.\d+\.\d+$/.test(host)) throw new Error('ip_or_empty')
  const parts = host.split('.').filter(Boolean)
  if (parts.length < 2) throw new Error('short')
  const mainDomain = `${parts[parts.length - 2]}.${parts[parts.length - 1]}`
  return `https://api.${mainDomain}/v1/session`
}

assert.equal(sessionUrlFromConsolePublicUrl('https://111.aaa.com'), 'https://api.aaa.com/v1/session')
assert.equal(
  sessionUrlFromConsolePublicUrl('http://panel.game.example:8080'),
  'https://api.game.example/v1/session',
)
try {
  sessionUrlFromConsolePublicUrl('https://203.0.113.1')
  assert.fail('expected throw')
} catch {
  /* ok */
}

console.log('sdkSessionUrl checks ok')