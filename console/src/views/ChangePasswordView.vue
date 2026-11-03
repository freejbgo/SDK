<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { changePassword, fetchBranding } from '../api/client'
import { clearSession, readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const oldPassword = ref('')
const newPassword = ref('')
const submitting = ref(false)
const wrongPassword = ref(false)

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    document.title = branding.browserTitle
  } catch {
    document.title = 'Shield'
  }
})

async function onSubmit() {
  if (submitting.value) {
    return
  }
  submitting.value = true
  wrongPassword.value = false
  try {
    await changePassword(oldPassword.value, newPassword.value)
    clearSession()
    await router.push('/login')
  } catch (err) {
    const msg = err instanceof Error ? err.message : ''
    if (msg === 'wrong_password') {
      wrongPassword.value = true
      return
    }
    if (msg === 'unauthorized') {
      clearSession()
      await router.push('/login')
      return
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AppShell>
    <main id="shield-change-password-page" class="page">
      <h1>{{ t('password.title') }}</h1>
      <form class="form" @submit.prevent="onSubmit">
        <label>
          <span>{{ t('password.old') }}</span>
          <input v-model="oldPassword" type="password" autocomplete="current-password" required />
        </label>
        <label>
          <span>{{ t('password.new') }}</span>
          <input v-model="newPassword" type="password" autocomplete="new-password" required minlength="8" />
        </label>
        <button type="submit" :disabled="submitting">{{ t('password.submit') }}</button>
        <p v-if="wrongPassword" class="error">{{ t('password.wrongOld') }}</p>
      </form>
    </main>
  </AppShell>
</template>

<style scoped>
.page {
  max-width: 24rem;
  margin: 0 auto;
  padding: 1rem;
  font-family: system-ui, sans-serif;
}
.form label {
  display: block;
  margin-bottom: 1rem;
}
.form input {
  display: block;
  width: 100%;
  margin-top: 0.25rem;
  padding: 0.5rem;
  box-sizing: border-box;
}
.form button {
  width: 100%;
  padding: 0.6rem;
}
.error {
  color: #b00020;
  margin-top: 0.75rem;
}
</style>
