<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import { fetchBranding, login, type Branding } from '../api/client'
import { saveSession } from '../auth/session'
import BrandMark from '../components/BrandMark.vue'
import LocaleSwitcher from '../components/LocaleSwitcher.vue'
import SiteFooter from '../components/SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { t, locale } = useI18n()
const router = useRouter()

const loginName = ref('')
const password = ref('')
const submitting = ref(false)
const loginError = ref(false)
const emailNotVerified = ref(false)
const branding = ref<Branding | null>(null)

onMounted(async () => {
  const loc = resolveLocale()
  locale.value = loc
  persistLocale(loc)
  try {
    branding.value = await fetchBranding()
    document.title = branding.value.browserTitle
  } catch {
    branding.value = {
      productName: 'Shield',
      browserTitle: 'Shield',
    }
  }
})

async function onSubmit() {
  if (submitting.value) {
    return
  }
  submitting.value = true
  loginError.value = false
  emailNotVerified.value = false
  try {
    const out = await login(loginName.value, password.value)
    saveSession(out.token, out.role)
    if (out.role === 'operator') {
      await router.push('/operator/nodes')
    } else {
      await router.push('/instances')
    }
  } catch (e) {
    if (e instanceof Error && e.message === 'email_not_verified') {
      emailNotVerified.value = true
    } else {
      loginError.value = true
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <main id="shield-login-page" class="auth-page">
    <header class="auth-page-top">
      <LocaleSwitcher />
    </header>
    <div class="auth-card">
      <header class="auth-brand">
        <BrandMark :branding="branding" />
        <h1>{{ branding?.browserTitle ?? 'Shield' }}</h1>
      </header>
      <form class="auth-form" @submit.prevent="onSubmit">
        <label>
          <span>{{ t('login.loginName') }}</span>
          <input
            v-model="loginName"
            type="text"
            name="loginName"
            autocomplete="username"
            required
            minlength="3"
            maxlength="32"
            pattern="[a-zA-Z0-9_]+"
          />
        </label>
        <label>
          <span>{{ t('login.password') }}</span>
          <input
            v-model="password"
            type="password"
            name="password"
            autocomplete="current-password"
            required
          />
        </label>
        <button type="submit" :disabled="submitting">{{ t('login.submit') }}</button>
        <p v-if="emailNotVerified" class="error">{{ t('login.errorEmailNotVerified') }}</p>
        <p v-else-if="loginError" class="error">{{ t('login.errorInvalid') }}</p>
        <p class="forgot">
          <RouterLink to="/forgot-password">{{ t('login.forgotPassword') }}</RouterLink>
        </p>
        <p v-if="branding?.registrationEnabled" class="auth-alt">
          {{ t('login.noAccount') }}
          <RouterLink to="/register">{{ t('login.createAccount') }}</RouterLink>
        </p>
      </form>
    </div>
    <SiteFooter />
  </main>
</template>