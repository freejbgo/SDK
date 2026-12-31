import assert from 'node:assert/strict'

/** Keep in sync with src/sdkSessionUrl.ts normalizeOptionalHttpUrl */
function normalizeOptionalHttpUrl(raw) {
  const s = raw.trim()
  if (!s) return ''
  if (/^https?:\/\//i.test(s)) return s
  return `https://${s}`
}

assert.equal(normalizeOptionalHttpUrl(''), '')
assert.equal(normalizeOptionalHttpUrl('  '), '')
assert.equal(normalizeOptionalHttpUrl('https://panel.example.com'), 'https://panel.example.com')
assert.equal(normalizeOptionalHttpUrl('http://panel.example.com'), 'http://panel.example.com')
assert.equal(normalizeOptionalHttpUrl('panel.example.com'), 'https://panel.example.com')
assert.equal(normalizeOptionalHttpUrl('  panel.example.com/path '), 'https://panel.example.com/path')

console.log('operator settings URL normalize checks ok')