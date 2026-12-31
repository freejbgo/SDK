import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), 'src')
const nodes = readFileSync(join(root, 'views/OperatorNodesView.vue'), 'utf8')
const settings = readFileSync(join(root, 'views/OperatorSettingsView.vue'), 'utf8')
const instanceDetail = readFileSync(join(root, 'views/InstanceDetailView.vue'), 'utf8')
const uuidPanel = readFileSync(join(root, 'components/InstanceUuidPanel.vue'), 'utf8')
const util = readFileSync(join(root, 'utils/copyToClipboard.ts'), 'utf8')

assert.match(util, /execCommand\('copy'\)/, 'copy helper must fall back to execCommand')
assert.match(nodes, /copyToClipboard/, 'nodes install copy must use copyToClipboard')
assert.doesNotMatch(nodes, /navigator\.clipboard\.writeText/, 'nodes view must not call clipboard API directly')
assert.match(settings, /copyToClipboard/, 'settings env copy must use copyToClipboard')
assert.doesNotMatch(settings, /navigator\.clipboard\.writeText/, 'settings view must not call clipboard API directly')
assert.match(instanceDetail, /copyToClipboard/, 'instance key copy must use copyToClipboard')
assert.doesNotMatch(instanceDetail, /navigator\.clipboard\.writeText/, 'instance detail must not call clipboard API directly')
assert.match(instanceDetail, /revealedKeyInput/, 'instance key reveal must use selectable readonly input')
assert.match(uuidPanel, /copyToClipboard/, 'instance UUID copy must use copyToClipboard')
assert.doesNotMatch(uuidPanel, /navigator\.clipboard\.writeText/, 'instance UUID panel must not call clipboard API directly')

console.log('copyToClipboard usage checks ok')