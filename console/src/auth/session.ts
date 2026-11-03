const tokenKey = 'shield.token'

export function saveToken(token: string) {
  sessionStorage.setItem(tokenKey, token)
}

export function clearToken() {
  sessionStorage.removeItem(tokenKey)
}

export function readToken(): string | null {
  return sessionStorage.getItem(tokenKey)
}
