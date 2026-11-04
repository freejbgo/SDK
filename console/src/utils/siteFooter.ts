import type { Branding } from '../api/client'

export function buildSiteFooterText(branding: Branding): string {
  const base = branding.footer ?? ''
  const release = import.meta.env.VITE_RELEASE ?? ''
  if (!branding.showVersion || release === '') {
    return base
  }
  if (base === '') {
    return release
  }
  return `${base} ${release}`
}
