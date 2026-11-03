import { logout as apiLogout } from '../api/client'
import { clearSession, readToken } from './session'

export async function logoutAndClearSession(): Promise<void> {
  const token = readToken()
  if (token) {
    try {
      await apiLogout(token)
    } catch {
      // Still clear local session per §13.
    }
  }
  clearSession()
}
