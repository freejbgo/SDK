<template>
  <AppShell>
    <main id="shield-operator-settings-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <p v-if="settingsLoadError" class="error">{{ settingsLoadError }}</p>
      <form v-if="settings" class="panel settings-form form-grid" @submit.prevent="onSave">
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
          <span>{{ t('settings.trialMaxInstances') }}</span>
          <input v-model.number="settings.trialMaxInstances" type="number" required min="1" step="1" />
        </label>
        <p class="hint">{{ t('settings.trialMaxInstancesHint') }}</p>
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
        <label>
          <span>{{ t('settings.smtpHost') }}</span>
          <input v-model="settings.smtpHost" type="text" :placeholder="t('settings.smtpHost')" />
        </label>
        <label>
          <span>{{ t('settings.smtpPort') }}</span>
          <input v-model.number="settings.smtpPort" type="number" min="1" max="65535" required />
        </label>
        <label>
          <span>{{ t('settings.smtpUser') }}</span>
          <input v-model="settings.smtpUser" type="text" autocomplete="off" />
        </label>
        <label>
          <span>{{ t('settings.smtpPassword') }}</span>
          <input
            v-model="settingsSmtpPassword"
            type="password"
            autocomplete="new-password"
            :placeholder="t('settings.smtpPasswordPlaceholder')"
          />
        </label>
        <p v-if="settings.smtpPasswordConfigured" class="hint">{{ t('settings.smtpPasswordConfigured') }}</p>
        <p class="hint">{{ t('settings.mailEnvHint') }}</p>
        <label>
          <span>{{ t('settings.smtpFrom') }}</span>
          <input v-model="settings.smtpFrom" type="email" :placeholder="t('settings.smtpFromPlaceholder')" />
        </label>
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
          {{ t('settings.backupLastSuccess') }}: {{ formatAt(settings.backupLastSuccessAt) }}
        </p>
        <button type="button" :disabled="backupRunning" @click="onBackupNow">
          {{ t('settings.backupRunNow') }}
        </button>
        <p v-if="backupOk" class="hint">{{ backupOk }}</p>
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
        <img v-if="faviconSrc" class="favicon-preview" :src="faviconSrc" alt="" width="48" height="48" />
        <section class="cdn-wizard">
          <h2 class="section">{{ t('settings.cdnWizardHeading') }}</h2>
          <p class="hint">{{ t('settings.cdnWizardIntro') }}</p>
          <label>
            <span>{{ t('settings.consolePublicUrl') }}</span>
            <input
              v-model="settings.consolePublicUrl"
              type="url"
              :placeholder="t('settings.consolePublicUrlPlaceholder')"
            />
          </label>
          <p class="hint">{{ t('settings.consolePublicUrlHint') }}</p>
        <ul class="cdn-steps">
          <li>{{ t('settings.cdnStep1') }}</li>
          <li>{{ t('settings.cdnStep2') }}</li>
          <li>{{ t('settings.cdnStep3') }}</li>
          <li>{{ t('settings.cdnStep4') }}</li>
        </ul>
        <p v-if="derivedSdkSessionUrl" class="hint">
          {{ t('settings.derivedSdkSessionUrl') }}:
          <code>{{ derivedSdkSessionUrl }}</code>
        </p>
        <p class="hint">{{ t('settings.cdnSessionHint') }}</p>
        <button
          type="button"
          :disabled="sdkRepacking || !settings?.consolePublicUrl?.trim()"
          @click="onSdkRepack"
        >
          {{ sdkRepacking ? t('settings.sdkRepacking') : t('settings.sdkRepack') }}
        </button>
        <p v-if="sdkRepackError" class="error">{{ sdkRepackError }}</p>
        <p v-if="sdkRepackOk" class="hint">{{ sdkRepackOk }}</p>
        <p v-if="installEnvSnippet" class="hint">{{ t('settings.installEnvSnippetHint') }}</p>
        <pre v-if="installEnvSnippet" class="env-snippet">{{ installEnvSnippet }}</pre>
        <button v-if="installEnvSnippet" type="button" @click="copyInstallEnv">
          {{ cdnCopied ? t('settings.cdnCopied') : t('settings.cdnCopyEnv') }}
        </button>
        <p v-if="copyEnvFailed" class="error">{{ t('common.copyFailed') }}</p>
        </section>
        <p v-if="saveError" class="error">{{ saveError }}</p>
        <p v-if="saveOk" class="hint">{{ t('settings.saveOk') }}</p>
        <button type="submit" :disabled="saving">{{ t('settings.save') }}</button>
      </form>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  fetchBranding,
  getOperatorSettings,
  operatorSettingsUpdatePayload,
  postOperatorBackupRun,
  postOperatorSdkRepack,
  saveOperatorSettings,
  uploadOperatorLogo,
  uploadOperatorFavicon,
  type OperatorSettings,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { copyToClipboard } from '../utils/copyToClipboard'
import { applyFaviconHref } from '../utils/favicon'
import { sessionUrlFromConsolePublicUrl } from '../sdkSessionUrl'
import { useBrandingTimeFormat } from '../composables/useBrandingTimeFormat'

const { t } = useI18n()
const { formatAt, setTimezone } = useBrandingTimeFormat()
const router = useRouter()

const title = ref('')
const settings = ref<OperatorSettings | null>(null)
/** Snapshot after last load/save; PATCH sends only fields that differ. */
const settingsBaseline = ref<OperatorSettings | null>(null)
const saving = ref(false)
const logoSrc = ref('')
const faviconSrc = ref('')
const logoError = ref(false)
const faviconError = ref(false)
const cdnCopied = ref(false)
const copyEnvFailed = ref(false)
const settingsSmtpPassword = ref('')
const sdkRepacking = ref(false)
const sdkRepackError = ref('')
const sdkRepackOk = ref('')
const backupRunning = ref(false)
const backupOk = ref('')
const backupError = ref('')
const saveError = ref('')
const settingsLoadError = ref('')
const saveOk = ref(false)
let logoVersion = 0

async function onBackupNow() {
  backupOk.value = ''
  backupError.value = ''
  backupRunning.value = true
  try {
    if (settings.value && settingsBaseline.value) {
      let payload = { ...settings.value }
      if (!payload.backupDirectory.trim()) {
        payload.backupDirectory = '/var/lib/shield/backups'
      }
      await saveOperatorSettings(payload, settingsBaseline.value, {
        smtpPassword: settingsSmtpPassword.value,
      })
      settingsSmtpPassword.value = ''
      try {
        await loadSettings()
      } catch {
        // settings saved; continue to backup
      }
    }
    await postOperatorBackupRun()
  } catch (err) {
    if (err instanceof Error && err.message === 'unauthorized') {
      backupError.value = t('settings.backupRunUnauthorized')
    } else if (err instanceof Error && err.message === 'update_settings_failed') {
      backupError.value = t('settings.saveFailed')
    } else if (err instanceof Error && err.message === 'backup_directory_invalid') {
      backupError.value = t('settings.backupRunDirectoryInvalid')
    } else if (err instanceof Error && err.message === 'backup_pg_dump_failed') {
      backupError.value = t('settings.backupRunPgDumpFailed')
    } else {
      backupError.value = t('settings.backupRunFailed')
    }
    backupRunning.value = false
    return
  }
  try {
    if (settings.value) {
      settings.value = await getOperatorSettings()
    }
    backupOk.value = t('settings.backupRunOk')
  } catch {
    backupOk.value = t('settings.backupRunOk')
    backupError.value = t('settings.backupRunReloadFailed')
  } finally {
    backupRunning.value = false
  }
}

const derivedSdkSessionUrl = computed(() => {
  const raw = settings.value?.consolePublicUrl?.trim() ?? ''
  if (!raw) {
    return ''
  }
  try {
    return sessionUrlFromConsolePublicUrl(raw)
  } catch {
    return ''
  }
})

const installEnvSnippet = computed(() => {
  const raw = settings.value?.consolePublicUrl?.trim() ?? ''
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
      'cd /opt/shield',
      '# If deploy/.env SHIELD_INSTALL_ROOT is not /opt/shield, cd there instead.',
      `export SHIELD_CONSOLE_PUBLIC_URL='${normalized}'`,
      'sudo -E bash ./scripts/repack-sdk-pc-sessionurl.sh',
      '# Usually 5–20 minutes; while running: docker ps (golang:*-alpine)',
    ].join('\n')
  } catch {
    return ''
  }
})

async function onSdkRepack() {
  sdkRepackError.value = ''
  sdkRepackOk.value = ''
  sdkRepacking.value = true
  try {
    if (settings.value && settingsBaseline.value) {
      const url = settings.value.consolePublicUrl.trim()
      if (!url) {
        sdkRepackError.value = t('settings.consolePublicUrlRequired')
        return
      }
      await saveOperatorSettings(settings.value, settingsBaseline.value, {
        smtpPassword: settingsSmtpPassword.value,
      })
      settingsSmtpPassword.value = ''
      try {
        await loadSettings()
      } catch {
        // settings saved; continue repack
      }
    }
    const out = await postOperatorSdkRepack()
    sdkRepackOk.value = `${out.sessionUrl} — ${out.message}`
  } catch (err) {
    const msg = err instanceof Error ? err.message : ''
    if (msg === 'update_settings_failed') {
      sdkRepackError.value = t('settings.saveFailed')
    } else if (msg === 'console_url_missing') {
      sdkRepackError.value = t('settings.consolePublicUrlRequired')
    } else {
      sdkRepackError.value =
        msg && msg !== 'sdk_repack_failed' && msg !== 'sdk_repack_bad_request' ? msg : t('settings.sdkRepackFailed')
    }
  } finally {
    sdkRepacking.value = false
  }
}

async function copyInstallEnv() {
  if (!installEnvSnippet.value) {
    return
  }
  copyEnvFailed.value = false
  cdnCopied.value = false
  const ok = await copyToClipboard(installEnvSnippet.value)
  if (!ok) {
    copyEnvFailed.value = true
    return
  }
  cdnCopied.value = true
  window.setTimeout(() => {
    cdnCopied.value = false
  }, 2000)
}

function applyBrandingTitles(branding: Awaited<ReturnType<typeof fetchBranding>>) {
  title.value = branding.operatorConsoleTitle ?? branding.productName
  document.title = branding.operatorConsoleTitle ?? branding.productName
  setTimezone(branding.timezone)
}

async function reloadBrandingPreviews() {
  try {
    const branding = await fetchBranding()
    applyBrandingTitles(branding)
    logoVersion += 1
    logoSrc.value = branding.logoUrl ? `${branding.logoUrl}?v=${logoVersion}` : ''
    const faviconBump = Date.now()
    faviconSrc.value = branding.faviconUrl ? `${branding.faviconUrl}?v=${faviconBump}` : ''
    if (branding.faviconUrl) {
      applyFaviconHref(`${branding.faviconUrl}?v=${faviconBump}`)
    }
  } catch {
    logoSrc.value = ''
    faviconSrc.value = ''
  }
}

async function loadSettings() {
  const loaded = await getOperatorSettings()
  settings.value = loaded
  settingsBaseline.value = { ...loaded }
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
    await reloadBrandingPreviews()
    settingsLoadError.value = ''
  } catch {
    settings.value = null
    settingsLoadError.value = t('settings.loadFailed')
  }
})

async function onSave() {
  if (saving.value || !settings.value || !settingsBaseline.value) {
    return
  }
  saveError.value = ''
  saveOk.value = false
  let payload = { ...settings.value }
  if (payload.backupEnabled && !payload.backupDirectory.trim()) {
    payload.backupDirectory = '/var/lib/shield/backups'
  }
  payload = { ...payload, ...operatorSettingsUpdatePayload(payload) }
  settings.value = payload
  saving.value = true
  try {
    const didSave = await saveOperatorSettings(payload, settingsBaseline.value, {
      smtpPassword: settingsSmtpPassword.value,
    })
    settingsSmtpPassword.value = ''
    if (!didSave) {
      saveError.value = t('settings.noChanges')
      saving.value = false
      return
    }
  } catch {
    saveError.value = t('settings.saveFailed')
    saving.value = false
    return
  }
  try {
    await loadSettings()
    await reloadBrandingPreviews()
    saveOk.value = true
    window.setTimeout(() => {
      saveOk.value = false
    }, 3000)
  } catch {
    saveError.value = t('settings.reloadAfterSaveFailed')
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
  } catch {
    logoError.value = true
    input.value = ''
    return
  }
  input.value = ''
  await reloadBrandingPreviews()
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
  } catch {
    faviconError.value = true
    input.value = ''
    return
  }
  input.value = ''
  await reloadBrandingPreviews()
}
</script>

