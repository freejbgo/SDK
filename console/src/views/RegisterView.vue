<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { fetchBranding, register, type Branding } from '../api/client'
import { saveSession } from '../auth/session'
import BrandMark from '../components/BrandMark.vue'
import LocaleSwitcher from '../components/LocaleSwitcher.vue'
import SiteFooter from '../components/SiteFooter.vue'
import UnknownView from './UnknownView.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { t, locale } = useI18n()
const router = useRouter()

const email = ref('')
const password = ref('')
const submitting = ref(false)
const branding = ref<Branding | null>(null)
const closed = ref(false)
const pendingVerification = ref(false)
const registerError = ref('')

onMounted(async () => {
  const loc = resolveLocale()
  locale.value = loc
  persistLocale(loc)
  try {
    branding.value = await fetchBranding()
    document.title = branding.value.browserTitle
    if (!branding.value.registrationEnabled) {
      closed.value = true
    }
  } catch {
    branding.value = {
      productName: 'Shield',
      browserTitle: 'Shield',
      logoUrl: '/v1/branding/logo',
      registrationEnabled: false,
    }
    closed.value = true
  }
})

async function onSubmit() {
  if (submitting.value || closed.value) {
    return
  }
  submitting.value = true
  registerError.value = ''
  pendingVerification.value = false
  try {
    const out = await register(email.value, password.value)
    if ('pendingVerification' in out) {
      pendingVerification.value = true
      return
    }
    saveSession(out.token, out.role)
    await router.push('/instances')
  } catch (e) {
    if (e instanceof Error && e.message === 'mail_unavailable') {
      registerError.value = t('register.mailUnavailable')
    } else {
      registerError.value = t('register.registerFailed')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UnknownView v-if="closed" />
  <main v-else id="shield-register-page" class="login-page">
    <header class="page-top">
      <LocaleSwitcher />
    </header>
    <header class="brand">
      <BrandMark :branding="branding" />
      <h1>{{ branding?.browserTitle ?? 'Shield' }}</h1>
    </header>
    <form class="form" @submit.prevent="onSubmit">
      <label>
        <span>{{ t('register.email') }}</span>
        <input v-model="email" type="email" name="email" autocomplete="username" required />
      </label>
      <label>
        <span>{{ t('register.password') }}</span>
        <input
          v-model="password"
          type="password"
          name="password"
          autocomplete="new-password"
          required
          minlength="8"
        />
      </label>
      <button type="submit" :disabled="submitting">{{ t('register.submit') }}</button>
      <p v-if="pendingVerification" class="hint">{{ t('register.pendingVerification') }}</p>
      <p v-if="registerError" class="error">{{ registerError }}</p>
    </form>
    <SiteFooter />
  </main>
</template>

<style scoped>
.page-top {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 1rem;
}
.login-page {
  max-width: 24rem;
  margin: 4rem auto;
  padding: 0 1rem;
  font-family: system-ui, sans-serif;
}
.brand {
  text-align: center;
  margin-bottom: 2rem;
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
</style>
