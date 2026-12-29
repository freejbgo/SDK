<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { fetchBranding, postForgotPassword, type Branding } from '../api/client'
import BrandMark from '../components/BrandMark.vue'
import LocaleSwitcher from '../components/LocaleSwitcher.vue'
import SiteFooter from '../components/SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { t, locale } = useI18n()
const email = ref('')
const busy = ref(false)
const done = ref(false)
const error = ref('')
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
  busy.value = true
  error.value = ''
  done.value = false
  try {
    await postForgotPassword(email.value.trim())
    done.value = true
  } catch (e) {
    if (e instanceof Error && e.message === 'mail_unavailable') {
      error.value = t('forgotPassword.mailUnavailable')
    } else {
      error.value = t('forgotPassword.failed')
    }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <header class="page-top">
      <LocaleSwitcher />
    </header>
    <header class="brand">
      <BrandMark :branding="branding" />
      <h1>{{ t('forgotPassword.title') }}</h1>
    </header>
    <form class="form" @submit.prevent="onSubmit">
      <label>
        <span>{{ t('forgotPassword.email') }}</span>
        <input v-model="email" type="email" required autocomplete="email" />
      </label>
      <button type="submit" :disabled="busy">{{ t('forgotPassword.submit') }}</button>
      <p v-if="done" class="hint">{{ t('forgotPassword.sentHint') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
    <p class="back">
      <RouterLink to="/login">{{ t('forgotPassword.backLogin') }}</RouterLink>
    </p>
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
  width: 100%;
  box-sizing: border-box;
}
.error {
  color: #b00;
}
.hint {
  color: #444;
  font-size: 0.9rem;
}
.back {
  margin-top: 1rem;
  text-align: center;
}
</style>