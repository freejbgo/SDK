import fs from 'node:fs'
import path from 'node:path'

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
