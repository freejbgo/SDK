<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useLogout } from '../composables/useLogout'
import { useI18n } from 'vue-i18n'

const { logout, label: logoutLabel } = useLogout()
const { t } = useI18n()
</script>

<template>
  <div class="shell">
    <header class="top">
      <RouterLink class="link" to="/account/password">{{ t('nav.changePassword') }}</RouterLink>
      <button type="button" class="logout" @click="logout">{{ logoutLabel }}</button>
    </header>
    <slot />
  </div>
</template>

<style scoped>
.top {
  display: flex;
  justify-content: flex-end;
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
