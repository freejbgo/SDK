<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useLogout } from '../composables/useLogout'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from './LocaleSwitcher.vue'
import SiteFooter from './SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'
import {
  endImpersonation,
  isImpersonating,
  readImpersonationEmail,
} from '../auth/session'

const { logout, label: logoutLabel } = useLogout()
const { t, locale } = useI18n()
const router = useRouter()

const impersonating = computed(() => isImpersonating())
const impersonationEmail = computed(() => readImpersonationEmail() ?? '')

function exitImpersonation() {
  if (endImpersonation()) {
    void router.push('/operator/customers')
  }
}

onMounted(() => {
  const loc = resolveLocale()
  locale.value = loc
  persistLocale(loc)
})
</script>

<template>
  <div class="shell">
    <div v-if="impersonating" class="impersonation-banner">
      <span>{{ t('impersonation.banner', { email: impersonationEmail }) }}</span>
      <button type="button" @click="exitImpersonation">{{ t('impersonation.exit') }}</button>
    </div>
    <header class="top">
      <LocaleSwitcher />
      <RouterLink class="link" to="/sdk">{{ t('nav.sdkDownload') }}</RouterLink>
      <RouterLink v-if="!impersonating" class="link" to="/account/password">{{
        t('nav.changePassword')
      }}</RouterLink>
      <button type="button" class="logout" @click="logout">{{ logoutLabel }}</button>
    </header>
    <slot />
    <SiteFooter />
  </div>
</template>

<style scoped>
.top {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 1rem;
  font-family: system-ui, sans-serif;
}
.link {
  color: inherit;
}
.logout {
  cursor: pointer;
}
.impersonation-banner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  background: #fff3cd;
  font-family: system-ui, sans-serif;
}
</style>
