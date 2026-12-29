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

const email = ref('')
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
      logoUrl: '/v1/branding/logo',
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
    const out = await login(email.value, password.value)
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
  <main id="shield-login-page" class="login-page">
    <header class="page-top">
      <LocaleSwitcher />
    </header>
    <header class="brand">
      <BrandMark :branding="branding" />
      <h1>{{ branding?.browserTitle ?? 'Shield' }}</h1>
    </header>
    <form class="form" @submit.prevent="onSubmit">
      <label>
        <span>{{ t('login.email') }}</span>
        <input v-model="email" type="email" name="email" autocomplete="username" required />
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
.error {
  color: #b00020;
  margin-top: 0.75rem;
}
</style>
