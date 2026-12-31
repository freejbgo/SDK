import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const view = readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'src/views/SdkDownloadView.vue'), 'utf8')

assert.match(view, /readRole/, 'sdk download must gate hints by role')
assert.match(view, /isOperator && .*sessionUrlOperatorIpHint/, 'IP session hint is operator-only')
assert.doesNotMatch(view, /sessionUrlIpHint/, 'removed customer-facing sessionUrlIpHint key')

console.log('sdk download hint checks ok')