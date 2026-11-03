<template>
  <AppShell>
    <main id="shield-operator-settings-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('operatorInstances.backToNodes') }}</RouterLink>
      </p>
      <section class="field">
        <label class="checkbox">
          <input v-model="emailVerificationRequired" type="checkbox" disabled />
          <span>{{ t('settings.emailVerification') }}</span>
        </label>
        <p class="hint">{{ t('settings.emailVerificationHint') }}</p>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import { fetchBranding } from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const emailVerificationRequired = ref(false)

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = branding.operatorConsoleTitle ?? branding.productName
    emailVerificationRequired.value = branding.emailVerificationRequired ?? false
  } catch {
    title.value = 'Settings'
  }
})
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.field {
  max-width: 32rem;
}
.checkbox {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.hint {
  margin: 0.5rem 0 0;
  color: #444;
  font-size: 0.95rem;
}
</style>
