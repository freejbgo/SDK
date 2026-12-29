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
  <main class="login-page">
    <header class="page-top">
      <LocaleSwitcher />
    </header>
    <header class="brand">
      <BrandMark :branding="branding" />
      <h1>{{ t('resetPassword.title') }}</h1>
    </header>
    <form v-if="token" class="form" @submit.prevent="onSubmit">
      <label>
        <span>{{ t('resetPassword.newPassword') }}</span>
        <input v-model="password" type="password" required minlength="8" autocomplete="new-password" />
      </label>
      <button type="submit" :disabled="busy">{{ t('resetPassword.submit') }}</button>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
    <p v-else class="error">{{ t('resetPassword.missingToken') }}</p>
    <p class="back">
      <RouterLink to="/login">{{ t('resetPassword.backLogin') }}</RouterLink>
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
.back {
  margin-top: 1rem;
  text-align: center;
}
</style>