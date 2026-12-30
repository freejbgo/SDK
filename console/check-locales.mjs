import fs from 'node:fs'
import path from 'node:path'
let baseCompile
try {
  ;({ baseCompile } = await import('@intlify/message-compiler'))
} catch {
  console.error('Run (cd console && npm ci) before check-locales (needs @intlify/message-compiler)')
  process.exit(1)
}

const dir = path.join(import.meta.dirname, 'src/locales')
const files = ['zh-Hans.json', 'zh-Hant.json', 'en.json']

function topKeys(name) {
  const raw = fs.readFileSync(path.join(dir, name), 'utf8')
  const obj = JSON.parse(raw)
  if (obj === null || typeof obj !== 'object' || Array.isArray(obj)) {
    throw new Error(`${name}: expected top-level object`)
  }
  return Object.keys(obj).sort()
}

const sets = files.map((f) => topKeys(f))
const base = sets[0].join('\0')
for (let i = 1; i < sets.length; i++) {
  if (sets[i].join('\0') !== base) {
    const onlyA = sets[0].filter((k) => !sets[i].includes(k))
    const onlyB = sets[i].filter((k) => !sets[0].includes(k))
    console.error(`locale keys differ: ${files[0]} vs ${files[i]}`)
    if (onlyA.length) console.error(`  only in ${files[0]}:`, onlyA.join(', '))
    if (onlyB.length) console.error(`  only in ${files[i]}:`, onlyB.join(', '))
    process.exit(1)
  }
}

console.log('locale top-level keys ok')

function walkMessages(obj, prefix, fileName) {
  for (const [key, value] of Object.entries(obj)) {
    const id = prefix ? `${prefix}.${key}` : key
    if (typeof value === 'string') {
      baseCompile(value, {
        onError: (err) => {
          throw new Error(`${fileName} ${id}: ${err.message} (code ${err.code})`)
        },
      })
    } else if (value !== null && typeof value === 'object' && !Array.isArray(value)) {
      walkMessages(value, id, fileName)
    }
  }
}

for (const fileName of files) {
  const raw = fs.readFileSync(path.join(dir, fileName), 'utf8')
  walkMessages(JSON.parse(raw), '', fileName)
}

console.log('locale message compile ok')
