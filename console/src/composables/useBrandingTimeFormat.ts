import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchBranding } from '../api/client'
import { formatInstant } from '../utils/formatTime'

/** Loads system_settings timezone from branding and formats UTC instants for display. */
export function useBrandingTimeFormat() {
  const { locale } = useI18n()
  const timezone = ref('UTC')

  function setTimezone(raw: string | undefined) {
    timezone.value = raw?.trim() || 'UTC'
  }

  async function loadTimezone() {
    try {
      const branding = await fetchBranding()
      setTimezone(branding.timezone)
    } catch {
      setTimezone(undefined)
    }
  }

  function formatAt(iso: string | null | undefined): string {
    if (!iso) {
      return ''
    }
    return formatInstant(iso, timezone.value, locale.value)
  }

  return { timezone, setTimezone, loadTimezone, formatAt }
}