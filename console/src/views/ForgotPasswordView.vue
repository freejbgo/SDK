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
    if (e instanceof Error && e.message === 'mail_send_failed') {
      error.value = t('forgotPassword.mailSendFailed')
    } else if (e instanceof Error && e.message === 'mail_unavailable') {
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
  <main class="auth-page">
    <header class="auth-page-top">
      <LocaleSwitcher />
    </header>
    <div class="auth-card">
      <header class="auth-brand">
        <BrandMark :branding="branding" />
        <h1>{{ t('forgotPassword.title') }}</h1>
      </header>
      <form class="auth-form" @submit.prevent="onSubmit">
      <label>
        <span>{{ t('forgotPassword.email') }}</span>
        <input v-model="email" type="email" required autocomplete="email" />
      </label>
      <button type="submit" :disabled="busy">{{ t('forgotPassword.submit') }}</button>
      <p v-if="done" class="hint">{{ t('forgotPassword.sentHint') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
      </form>
      <p class="auth-form forgot">
        <RouterLink to="/login">{{ t('forgotPassword.backLogin') }}</RouterLink>
      </p>
    </div>
    <SiteFooter />
  </main>
</template>