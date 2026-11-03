export type Branding = {
  productName: string
  browserTitle: string
  logoUrl: string
}

export async function fetchBranding(): Promise<Branding> {
  const resp = await fetch('/v1/branding', { headers: { Accept: 'application/json' } })
  if (!resp.ok) {
    throw new Error('branding unavailable')
  }
  const data = (await resp.json()) as Branding
  return data
}

export async function login(email: string, password: string): Promise<void> {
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
}
