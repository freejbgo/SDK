/** Prefer login name for operator UI; fall back to email for legacy API rows. */
export function customerLoginLabel(loginName: string | undefined, email: string): string {
  const ln = loginName?.trim()
  if (ln) {
    return ln
  }
  return email
}