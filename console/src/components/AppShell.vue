<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useLogout } from '../composables/useLogout'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from './LocaleSwitcher.vue'
import SiteFooter from './SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'
import {
  endImpersonation,
  isImpersonating,
  readImpersonationEmail,
  readRole,
} from '../auth/session'
import { fetchBranding, type Branding } from '../api/client'

const { logout, label: logoutLabel } = useLogout()
const { t, locale } = useI18n()
const branding = ref<Branding | null>(null)
const logoFailed = ref(false)

const impersonating = computed(() => isImpersonating())
const impersonationEmail = computed(() => readImpersonationEmail() ?? '')
const isOperator = computed(() => readRole() === 'operator')

const sidebarTitle = computed(() => {
  if (!branding.value) {
    return 'Shield'
  }
  if (isOperator.value) {
    return branding.value.operatorConsoleTitle || branding.value.productName
  }
  return branding.value.customerConsoleTitle || branding.value.productName
})

function exitImpersonation() {
  if (endImpersonation()) {
    window.location.href = '/operator/customers'
  }
}

function onLogoError() {
  logoFailed.value = true
}

onMounted(async () => {
  const loc = resolveLocale()
  locale.value = loc
  persistLocale(loc)
  try {
    branding.value = await fetchBranding()
    const title =
      isOperator.value
        ? branding.value.operatorConsoleTitle || branding.value.productName
        : branding.value.customerConsoleTitle || branding.value.productName
    document.title = title
  } catch {
    branding.value = {
      productName: 'Shield',
      browserTitle: 'Shield',
      logoUrl: '',
    }
  }
})
</script>

<template>
  <div class="app-shell">
    <aside class="app-sidebar">
      <div class="app-sidebar-brand">
        <img
          v-if="branding?.logoUrl && !logoFailed"
          class="logo"
          :src="branding.logoUrl"
          :alt="branding.productName"
          @error="onLogoError"
        />
        <p class="product-name">{{ sidebarTitle }}</p>
      </div>

      <template v-if="isOperator">
        <p class="app-nav-label">{{ t('nav.operatorSection') }}</p>
        <nav class="app-nav" :aria-label="t('nav.operatorSection')">
          <RouterLink to="/operator/nodes">{{ t('nav.nodes') }}</RouterLink>
          <RouterLink to="/operator/node-groups">{{ t('nav.nodeGroups') }}</RouterLink>
          <RouterLink to="/operator/customers">{{ t('customers.nav') }}</RouterLink>
          <RouterLink to="/operator/instances">{{ t('operatorInstances.viewInstances') }}</RouterLink>
          <RouterLink to="/operator/usage">{{ t('usage.nav') }}</RouterLink>
          <RouterLink to="/operator/alerts">{{ t('alerts.nav') }}</RouterLink>
          <RouterLink to="/operator/audit">{{ t('audit.nav') }}</RouterLink>
          <RouterLink to="/operator/settings">{{ t('settings.nav') }}</RouterLink>
          <RouterLink to="/operator/security/ip-access">{{ t('ipAccess.nav') }}</RouterLink>
          <RouterLink v-if="!impersonating" to="/account/password">{{ t('nav.changePassword') }}</RouterLink>
        </nav>
      </template>
      <template v-else>
        <p class="app-nav-label">{{ t('nav.customerSection') }}</p>
        <nav class="app-nav" :aria-label="t('nav.customerSection')">
          <RouterLink to="/instances">{{ t('nav.myInstances') }}</RouterLink>
          <RouterLink to="/sdk">{{ t('nav.sdkDownload') }}</RouterLink>
          <RouterLink v-if="!impersonating" to="/account/password">{{ t('nav.changePassword') }}</RouterLink>
        </nav>
      </template>

      <div class="app-sidebar-footer">
        <LocaleSwitcher />
        <button type="button" class="sidebar-logout" @click="logout">{{ logoutLabel }}</button>
      </div>
    </aside>

    <div class="app-main">
      <div v-if="impersonating" class="impersonation-banner">
        <span>{{ t('impersonation.banner', { email: impersonationEmail }) }}</span>
        <button type="button" @click="exitImpersonation">{{ t('impersonation.exit') }}</button>
      </div>
      <div class="app-content">
        <slot />
      </div>
      <SiteFooter />
    </div>
  </div>
</template>

<style scoped>
.sidebar-logout {
  width: 100%;
  text-align: left;
  padding: 0.5rem 0.65rem;
  border-radius: 6px;
  border: 1px solid rgb(255 255 255 / 0.15);
  background: transparent;
  color: #e2e8f0;
  font-size: 0.9rem;
  font-weight: 500;
}

.sidebar-logout:hover {
  background: rgb(255 255 255 / 0.08);
  border-color: rgb(255 255 255 / 0.25);
}
</style>