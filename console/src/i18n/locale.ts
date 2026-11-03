export type ShieldLocale = 'zh-Hans' | 'zh-Hant' | 'en'

const validLocales = new Set<ShieldLocale>(['zh-Hans', 'zh-Hant', 'en'])

export function resolveLocale(): ShieldLocale {
  const stored = localStorage.getItem('shield.locale')
  if (stored && validLocales.has(stored as ShieldLocale)) {
    return stored as ShieldLocale
  }
  const lang = (navigator.language || '').trim()
  const lower = lang.toLowerCase()
  if (lower === 'zh-tw' || lower === 'zh-hk' || lower === 'zh-mo' || lower.startsWith('zh-hant')) {
    return 'zh-Hant'
  }
  if (lower === 'zh-cn' || lower === 'zh-sg' || lower.startsWith('zh-hans')) {
    return 'zh-Hans'
  }
  if (lower.startsWith('zh')) {
    return 'zh-Hans'
  }
  return 'en'
}

export function persistLocale(locale: ShieldLocale) {
  localStorage.setItem('shield.locale', locale)
}
