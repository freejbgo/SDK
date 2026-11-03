import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { logoutAndClearSession } from '../auth/logout'

export function useLogout() {
  const router = useRouter()
  const { t } = useI18n()

  async function logout() {
    await logoutAndClearSession()
    await router.push('/login')
  }

  return { logout, label: t('nav.logout') }
}
