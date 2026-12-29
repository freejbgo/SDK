<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { fetchBranding, postResetPasswordWithToken, type Branding } from '../api/client'
import BrandMark from '../components/BrandMark.vue'
import LocaleSwitcher from '../components/LocaleSwitcher.vue'
import SiteFooter from '../components/SiteFooter.vue'
import { persistLocale, resolveLocale } from '../i18n/locale'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const password = ref('')
const busy = ref(false)
const error = ref('')
const branding = ref<Branding | null>(null)

const token = computed(() => {
  const q = route.query.token
  return typeof q === 'string' ? q : ''
})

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
  if (!token.value) {
    return
  }
  busy.value = true
  error.value = ''
  try {
    await postResetPasswordWithToken(token.value, password.value)
    await router.replace('/login')
  } catch (e) {
    if (e instanceof Error && e.message === 'invalid_token') {
      error.value = t('resetPassword.invalidToken')
    } else {
      error.value = t('resetPassword.failed')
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
        <h1>{{ t('resetPassword.title') }}</h1>
      </header>
      <form v-if="token" class="auth-form" @submit.prevent="onSubmit">
        <label>
          <span>{{ t('resetPassword.newPassword') }}</span>
          <input v-model="password" type="password" required minlength="8" autocomplete="new-password" />
        </label>
        <button type="submit" :disabled="busy">{{ t('resetPassword.submit') }}</button>
        <p v-if="error" class="error">{{ error }}</p>
      </form>
      <p v-else class="error">{{ t('resetPassword.missingToken') }}</p>
      <p class="auth-form forgot">
        <RouterLink to="/login">{{ t('resetPassword.backLogin') }}</RouterLink>
      </p>
    </div>
    <SiteFooter />
  </main>
</template>