export type Branding = {
  productName: string
  browserTitle: string
  customerConsoleTitle?: string
  operatorConsoleTitle?: string
  logoUrl: string
  registrationEnabled?: boolean
}

export type AuthResult = {
  token: string
  role: string
}

export async function fetchBranding(): Promise<Branding> {
  const resp = await fetch('/v1/branding', { headers: { Accept: 'application/json' } })
  if (!resp.ok) {
    throw new Error('branding unavailable')
  }
  const data = (await resp.json()) as Branding
  return data
}

export async function login(email: string, password: string): Promise<AuthResult> {
  const resp = await fetch('/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ email, password }),
  })
  if (resp.status === 401) {
    throw new Error('unauthorized')
  }
  if (!resp.ok) {
    throw new Error('login failed')
  }
  return (await resp.json()) as AuthResult
}

export async function register(email: string, password: string): Promise<AuthResult> {
  const resp = await fetch('/v1/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ email, password }),
  })
  if (!resp.ok) {
    throw new Error('register failed')
  }
  return (await resp.json()) as AuthResult
}

export async function logout(token: string): Promise<void> {
  const resp = await fetch('/v1/auth/logout', {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
  })
  if (resp.status !== 204 && !resp.ok) {
    throw new Error('logout failed')
  }
}
