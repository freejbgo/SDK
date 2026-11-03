const tokenKey = 'shield.token'
const roleKey = 'shield.role'

export function saveSession(token: string, role: string) {
  sessionStorage.setItem(tokenKey, token)
  sessionStorage.setItem(roleKey, role)
}

export function saveToken(token: string) {
  sessionStorage.setItem(tokenKey, token)
}

export function clearSession() {
  sessionStorage.removeItem(tokenKey)
  sessionStorage.removeItem(roleKey)
}

export function clearToken() {
  clearSession()
}

export function readToken(): string | null {
  return sessionStorage.getItem(tokenKey)
}

export function readRole(): string | null {
  return sessionStorage.getItem(roleKey)
}
