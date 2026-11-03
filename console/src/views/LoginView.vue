<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchBranding, login, type Branding } from '../api/client'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { t, locale } = useI18n()

const email = ref('')
const password = ref('')
const submitting = ref(false)
const loginError = ref(false)
const branding = ref<Branding | null>(null)
const logoFailed = ref(false)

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
  try {
    await login(email.value, password.value)
  } catch {
    loginError.value = true
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <main id="shield-login-page" class="login-page">
    <header class="brand">
      <img
        v-if="branding && !logoFailed"
        class="logo"
        :src="branding.logoUrl"
        :alt="branding.productName"
        @error="logoFailed = true"
      />
      <h1>{{ branding?.browserTitle ?? branding?.productName ?? 'Shield' }}</h1>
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
      <p v-if="loginError" class="error">{{ t('login.errorInvalid') }}</p>
    </form>
  </main>
</template>

<style scoped>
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
.logo {
  max-height: 4rem;
  margin-bottom: 0.75rem;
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
