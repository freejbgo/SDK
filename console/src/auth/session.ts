const tokenKey = 'shield.token'
const roleKey = 'shield.role'
const operatorReturnTokenKey = 'shield.operatorReturnToken'
const operatorReturnRoleKey = 'shield.operatorReturnRole'
const impersonationEmailKey = 'shield.impersonationEmail'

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
  sessionStorage.removeItem(operatorReturnTokenKey)
  sessionStorage.removeItem(operatorReturnRoleKey)
  sessionStorage.removeItem(impersonationEmailKey)
}

export function beginImpersonation(operatorToken: string, operatorRole: string, customerToken: string, email: string) {
  sessionStorage.setItem(operatorReturnTokenKey, operatorToken)
  sessionStorage.setItem(operatorReturnRoleKey, operatorRole)
  sessionStorage.setItem(impersonationEmailKey, email)
  sessionStorage.setItem(tokenKey, customerToken)
  sessionStorage.setItem(roleKey, 'customer')
}

export function isImpersonating(): boolean {
  return sessionStorage.getItem(operatorReturnTokenKey) != null
}

export function readImpersonationEmail(): string | null {
  return sessionStorage.getItem(impersonationEmailKey)
}

export function endImpersonation(): boolean {
  const operatorToken = sessionStorage.getItem(operatorReturnTokenKey)
  const operatorRole = sessionStorage.getItem(operatorReturnRoleKey)
  if (!operatorToken || !operatorRole) {
    return false
  }
  sessionStorage.setItem(tokenKey, operatorToken)
  sessionStorage.setItem(roleKey, operatorRole)
  sessionStorage.removeItem(operatorReturnTokenKey)
  sessionStorage.removeItem(operatorReturnRoleKey)
  sessionStorage.removeItem(impersonationEmailKey)
  return true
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
