import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), 'src/views')
const login = readFileSync(join(root, 'LoginView.vue'), 'utf8')
const register = readFileSync(join(root, 'RegisterView.vue'), 'utf8')

assert.match(login, /registrationEnabled[\s\S]*RouterLink[^>]+to="\/register"/, 'login must link to /register when registration is open')
assert.match(register, /RouterLink[^>]+to="\/login"/, 'register must link back to /login')

console.log('login/register entry checks ok')