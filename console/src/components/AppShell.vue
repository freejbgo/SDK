<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useLogout } from '../composables/useLogout'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from './LocaleSwitcher.vue'
import SiteFooter from './SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { logout, label: logoutLabel } = useLogout()
const { t, locale } = useI18n()

onMounted(() => {
  const loc = resolveLocale()
  locale.value = loc
  persistLocale(loc)
})
</script>

<template>
  <div class="shell">
    <header class="top">
      <LocaleSwitcher />
      <RouterLink class="link" to="/sdk">{{ t('nav.sdkDownload') }}</RouterLink>
      <RouterLink class="link" to="/account/password">{{ t('nav.changePassword') }}</RouterLink>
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
</style>
