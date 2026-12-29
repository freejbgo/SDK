<template>
  <AppShell>
    <main id="shield-operator-settings-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('operatorInstances.backToNodes') }}</RouterLink>
      </p>
      <form v-if="settings" class="form" @submit.prevent="onSave">
        <h2 class="section">{{ t('settings.brandingTitles') }}</h2>
        <label>
          <span>{{ t('settings.productName') }}</span>
          <input v-model="settings.productName" type="text" required maxlength="64" />
        </label>
        <label>
          <span>{{ t('settings.browserTitle') }}</span>
          <input v-model="settings.browserTitle" type="text" required maxlength="64" />
        </label>
        <label>
          <span>{{ t('settings.customerConsoleTitle') }}</span>
          <input v-model="settings.customerConsoleTitle" type="text" required maxlength="64" />
        </label>
        <label>
          <span>{{ t('settings.operatorConsoleTitle') }}</span>
          <input v-model="settings.operatorConsoleTitle" type="text" required maxlength="64" />
        </label>
        <label>
          <span>{{ t('settings.footer') }}</span>
          <textarea v-model="settings.footer" rows="2" maxlength="512" />
        </label>
        <label class="checkbox">
          <input v-model="settings.showVersion" type="checkbox" />
          <span>{{ t('settings.showVersion') }}</span>
        </label>
        <label>
          <span>{{ t('settings.timezone') }}</span>
          <input v-model="settings.timezone" type="text" required />
        </label>
        <label class="checkbox">
          <input v-model="settings.registrationEnabled" type="checkbox" />
          <span>{{ t('settings.registrationEnabled') }}</span>
        </label>
        <section class="field">
          <label class="checkbox">
            <input v-model="settings.emailVerificationRequired" type="checkbox" />
            <span>{{ t('settings.emailVerification') }}</span>
          </label>
          <p class="hint">{{ t('settings.emailVerificationHint') }}</p>
        </section>
        <h2 class="section">{{ t('settings.listAndTrial') }}</h2>
        <label>
          <span>{{ t('settings.pageSize') }}</span>
          <input
            v-model.number="settings.pageSize"
            type="number"
            required
            min="10"
            max="100"
            step="1"
          />
        </label>
        <p class="hint">{{ t('settings.pageSizeHint') }}</p>
        <label>
          <span>{{ t('settings.trialDays') }}</span>
          <input v-model.number="settings.trialDays" type="number" required min="1" step="1" />
        </label>
        <label>
          <span>{{ t('settings.trialDeviceLimit') }}</span>
          <input v-model.number="settings.trialDeviceLimit" type="number" required min="1" step="1" />
        </label>
        <label>
          <span>{{ t('settings.trialConcurrency') }}</span>
          <input v-model.number="settings.trialConcurrency" type="number" required min="1" step="1" />
        </label>
        <label>
          <span>{{ t('settings.trialBandwidthMbps') }}</span>
          <input v-model.number="settings.trialBandwidthMbps" type="number" required min="1" step="1" />
        </label>
        <p class="hint">{{ t('settings.trialDefaultsHint') }}</p>
        <h2 class="section">{{ t('settings.mailHeading') }}</h2>
        <label class="checkbox">
          <input v-model="settings.mailEnabled" type="checkbox" />
          <span>{{ t('settings.mailEnabled') }}</span>
        </label>
        <p class="hint">{{ t('settings.mailEnvHint') }}</p>
        <label>
          <span>{{ t('settings.smtpFrom') }}</span>
          <input v-model="settings.smtpFrom" type="email" :placeholder="t('settings.smtpFromPlaceholder')" />
        </label>
        <label>
          <span>{{ t('settings.consolePublicUrl') }}</span>
          <input v-model="settings.consolePublicUrl" type="url" :placeholder="t('settings.consolePublicUrlPlaceholder')" />
        </label>
        <p class="hint">{{ t('settings.consolePublicUrlHint') }}</p>
        <label>
          <span>{{ t('settings.operatorNotifyEmail') }}</span>
          <input v-model="settings.operatorNotifyEmail" type="email" :placeholder="t('settings.operatorNotifyEmailPlaceholder')" />
        </label>
        <p class="hint">{{ t('settings.operatorNotifyEmailHint') }}</p>
        <label>
          <span>{{ t('settings.alertWebhookUrl') }}</span>
          <input v-model="settings.alertWebhookUrl" type="url" :placeholder="t('settings.alertWebhookPlaceholder')" />
        </label>
        <p class="hint">{{ t('settings.alertWebhookHint') }}</p>
        <h2 class="section">{{ t('settings.backupHeading') }}</h2>
        <label class="checkbox">
          <input v-model="settings.backupEnabled" type="checkbox" />
          <span>{{ t('settings.backupEnabled') }}</span>
        </label>
        <p class="hint">{{ t('settings.backupHint') }}</p>
        <label>
          <span>{{ t('settings.backupDirectory') }}</span>
          <input v-model="settings.backupDirectory" type="text" placeholder="/var/lib/shield/backups" />
        </label>
        <label>
          <span>{{ t('settings.backupTimeLocal') }}</span>
          <input v-model="settings.backupTimeLocal" type="time" required />
        </label>
        <p class="hint">{{ t('settings.backupTimeHint') }}</p>
        <label>
          <span>{{ t('settings.backupRetentionDays') }}</span>
          <input v-model.number="settings.backupRetentionDays" type="number" min="1" max="90" required />
        </label>
        <p v-if="settings.backupLastSuccessAt" class="hint">
          {{ t('settings.backupLastSuccess') }}: {{ settings.backupLastSuccessAt }}
        </p>
        <button type="button" :disabled="backupRunning" @click="onBackupNow">
          {{ t('settings.backupRunNow') }}
        </button>
        <p v-if="backupError" class="error">{{ backupError }}</p>
        <label>
          <span>{{ t('settings.logoUpload') }}</span>
          <input type="file" accept="image/png" @change="onLogoSelected" />
        </label>
        <p v-if="logoError" class="error">{{ t('settings.logoUploadFailed') }}</p>
        <img v-if="logoSrc" class="logo" :src="logoSrc" alt="" />
        <label>
          <span>{{ t('settings.faviconUpload') }}</span>
          <input type="file" accept="image/png,image/x-icon,.ico" @change="onFaviconSelected" />
        </label>
        <p v-if="faviconError" class="error">{{ t('settings.faviconUploadFailed') }}</p>
        <button type="submit" :disabled="saving">{{ t('settings.save') }}</button>
      </form>

      <section class="cdn-wizard">
        <h2 class="section">{{ t('settings.cdnWizardHeading') }}</h2>
        <p class="hint">{{ t('settings.cdnWizardIntro') }}</p>
        <ul class="cdn-steps">
          <li>{{ t('settings.cdnStep1') }}</li>
          <li>{{ t('settings.cdnStep2') }}</li>
          <li>{{ t('settings.cdnStep3') }}</li>
          <li>{{ t('settings.cdnStep4') }}</li>
        </ul>
        <label>
          <span>{{ t('settings.cdnPublicUrl') }}</span>
          <input v-model="cdnPublicUrl" type="url" :placeholder="t('settings.cdnPublicUrlPlaceholder')" />
        </label>
        <p class="hint">{{ t('settings.cdnSessionHint') }}</p>
        <pre v-if="installEnvSnippet" class="env-snippet">{{ installEnvSnippet }}</pre>
        <button v-if="installEnvSnippet" type="button" @click="copyInstallEnv">
          {{ cdnCopied ? t('settings.cdnCopied') : t('settings.cdnCopyEnv') }}
        </button>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  fetchBranding,
  getOperatorSettings,
  postOperatorBackupRun,
  updateOperatorSettings,
  uploadOperatorLogo,
  uploadOperatorFavicon,
  type OperatorSettings,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { applyFaviconHref } from '../utils/favicon'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const settings = ref<OperatorSettings | null>(null)
const saving = ref(false)
const logoSrc = ref('')
const logoError = ref(false)
const faviconError = ref(false)
const cdnPublicUrl = ref('')
const cdnCopied = ref(false)
const backupRunning = ref(false)
const backupError = ref('')
let logoVersion = 0

async function onBackupNow() {
  backupError.value = ''
  backupRunning.value = true
  try {
    await postOperatorBackupRun()
    if (settings.value) {
      settings.value = await getOperatorSettings()
    }
  } catch {
    backupError.value = t('settings.backupRunFailed')
  } finally {
    backupRunning.value = false
  }
}

const installEnvSnippet = computed(() => {
  const raw = cdnPublicUrl.value.trim()
  if (!raw) {
    return ''
  }
  let url = raw
  if (!/^https?:\/\//i.test(url)) {
    url = `https://${url}`
  }
  try {
    const parsed = new URL(url)
    if (parsed.protocol !== 'https:' && parsed.protocol !== 'http:') {
      return ''
    }
    const normalized = parsed.protocol === 'https:' ? parsed.origin : `https://${parsed.host}`
    return [
      `export SHIELD_PANEL_PUBLIC_URL=${normalized}`,
      '# Re-run install (or redeploy SDK zip) so PC libraries get this SessionURL:',
      `sudo SHIELD_PANEL_PUBLIC_URL=${normalized} bash install.sh`,
    ].join('\n')
  } catch {
    return ''
  }
})

async function copyInstallEnv() {
  if (!installEnvSnippet.value) {
    return
  }
  await navigator.clipboard.writeText(installEnvSnippet.value)
  cdnCopied.value = true
  window.setTimeout(() => {
    cdnCopied.value = false
  }, 2000)
}

function applyBrandingTitles(branding: Awaited<ReturnType<typeof fetchBranding>>) {
  title.value = branding.operatorConsoleTitle ?? branding.productName
  document.title = branding.operatorConsoleTitle ?? branding.productName
}

async function reloadLogo() {
  try {
    const branding = await fetchBranding()
    applyBrandingTitles(branding)
    logoVersion += 1
    logoSrc.value = `${branding.logoUrl}?v=${logoVersion}`
  } catch {
    logoSrc.value = ''
  }
}

async function loadSettings() {
  settings.value = await getOperatorSettings()
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    applyBrandingTitles(branding)
  } catch {
    title.value = 'Settings'
  }
  try {
    await loadSettings()
    await reloadLogo()
  } catch {
    settings.value = null
  }
})

async function onSave() {
  if (saving.value || !settings.value) {
    return
  }
  saving.value = true
  try {
    await updateOperatorSettings(settings.value)
    await loadSettings()
    await reloadLogo()
  } finally {
    saving.value = false
  }
}

async function onLogoSelected(ev: Event) {
  logoError.value = false
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    return
  }
  try {
    await uploadOperatorLogo(file)
    await reloadLogo()
  } catch {
    logoError.value = true
  } finally {
    input.value = ''
  }
}

async function onFaviconSelected(ev: Event) {
  faviconError.value = false
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    return
  }
  try {
    await uploadOperatorFavicon(file)
    const branding = await fetchBranding()
    if (branding.faviconUrl) {
      applyFaviconHref(`${branding.faviconUrl}?v=${Date.now()}`)
    }
  } catch {
    faviconError.value = true
  } finally {
    input.value = ''
  }
}
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.form {
  display: grid;
  gap: 0.75rem;
  max-width: 28rem;
}
.section {
  margin: 0.5rem 0 0;
  font-size: 1rem;
  font-weight: 600;
}
.form label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.form textarea {
  font: inherit;
  resize: vertical;
}
.checkbox {
  flex-direction: row !important;
  align-items: center;
}
.field {
  margin: 0;
}
.hint {
  margin: 0.5rem 0 0;
  color: #444;
  font-size: 0.95rem;
}
.logo {
  max-width: 12rem;
  max-height: 4rem;
}
.error {
  color: #842029;
}
.cdn-wizard {
  margin-top: 2.5rem;
  max-width: 36rem;
  display: grid;
  gap: 0.75rem;
}
.cdn-steps {
  margin: 0;
  padding-left: 1.25rem;
  color: #333;
}
.env-snippet {
  margin: 0;
  padding: 0.75rem;
  background: #f5f5f5;
  border: 1px solid #ccc;
  font-size: 0.85rem;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
