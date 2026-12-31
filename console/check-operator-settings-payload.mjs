import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const clientTs = readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'src/api/client.ts'), 'utf8')
assert.match(
  clientTs,
  /postOperatorBackupRun[\s\S]*?authHeaders\(\)/,
  'postOperatorBackupRun must send Authorization via authHeaders()',
)
assert.match(clientTs, /patchOperatorSettings[\s\S]*?method: 'PATCH'/, 'settings save must use PATCH')
assert.match(clientTs, /operatorSettingsPatchPayload/, 'settings save must diff against baseline')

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