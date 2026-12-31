<template>
  <AppShell>
    <main id="shield-sdk-download-page" class="page">
      <header class="page-header">
        <h1>{{ t('sdkDownload.title') }}</h1>
      </header>
      <section class="panel sdk-meta">
      <p class="intro">{{ t('sdkDownload.intro') }}</p>
      <p class="intro hint">{{ t('sdkDownload.introDoc') }}</p>
      <div v-if="info" class="meta">
        <p>
          <strong>{{ t('sdkDownload.version') }}:</strong> {{ info.version }}
        </p>
        <p v-if="isOperator && showVersionBranchHint" class="hint">{{ t('sdkDownload.versionBranchHint') }}</p>
        <p>
          <strong>{{ t('sdkDownload.size') }}:</strong> {{ formatSize(info.sizeBytes) }}
        </p>
        <p class="sha">
          <strong>{{ t('sdkDownload.sha256') }}:</strong> {{ info.sha256 }}
        </p>
        <p>
          <strong>{{ t('sdkDownload.platforms') }}:</strong> {{ t('sdkDownload.platformList') }}
        </p>
        <p class="hint">
          {{ t('sdkDownload.sessionUrlHint') }}:
          <code>{{ pcSessionUrl }}</code>
        </p>
        <p v-if="isOperator && info?.sessionUrl" class="hint">{{ t('sdkDownload.sessionUrlFromSettings') }}</p>
        <p v-else-if="isOperator && sessionUrlLooksLikeIp" class="hint">{{ t('sdkDownload.sessionUrlOperatorIpHint') }}</p>
        <p v-if="instanceId" class="hint">
          {{ t('sdkDownload.instanceHint') }}: <code>{{ instanceId }}</code>
        </p>
        <button type="button" :disabled="downloading" @click="onDownload">
          {{ downloading ? t('sdkDownload.downloading') : t('sdkDownload.download') }}
        </button>
      </div>
      <p v-if="downloadError" class="error">{{ downloadError }}</p>
      <p v-else-if="loadFailed" class="error">{{ t('sdkDownload.unavailable') }}</p>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { createSdkDownloadTicket, fetchSdkPackageInfo, type SdkPackageInfo } from '../api/client'
import { readRole, readToken } from '../auth/session'
import { controlInstallUrl } from '../controlInstallUrl'
import { sessionUrlFromConsolePublicUrl } from '../sdkSessionUrl'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()

const info = ref<SdkPackageInfo | null>(null)
const loadFailed = ref(false)
const downloading = ref(false)
const downloadError = ref('')

const isOperator = computed(() => readRole() === 'operator')

const instanceId = computed(() => {
  const q = route.query.instanceId
  return typeof q === 'string' && q.length > 0 ? q : ''
})

const pcSessionUrl = computed(() => {
  if (info.value?.sessionUrl) {
    return info.value.sessionUrl
  }
  try {
    const base = controlInstallUrl(window.location)
    return sessionUrlFromConsolePublicUrl(base)
  } catch {
    const base = controlInstallUrl(window.location)
    return `${base}/v1/session`
  }
})

const showVersionBranchHint = computed(() => {
  const v = info.value?.version?.trim().toLowerCase() ?? ''
  return v === 'main' || v === 'dev' || v === 'master'
})

const sessionUrlLooksLikeIp = computed(() => {
  const u = pcSessionUrl.value
  try {
    const host = new URL(u).hostname
    return /^\d+\.\d+\.\d+\.\d+$/.test(host) || host.includes(':')
  } catch {
    return false
  }
})

function formatSize(bytes: number) {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`
}

function triggerBrowserDownload(path: string) {
  const url = new URL(path, window.location.href).href
  const a = document.createElement('a')
  a.href = url
  a.rel = 'noopener'
  a.style.display = 'none'
  document.body.appendChild(a)
  a.click()
  window.setTimeout(() => {
    document.body.removeChild(a)
  }, 0)
}

async function onDownload() {
  downloading.value = true
  downloadError.value = ''
  try {
    const { path } = await createSdkDownloadTicket()
    triggerBrowserDownload(path)
  } catch {
    downloadError.value = t('sdkDownload.downloadFailed')
  } finally {
    downloading.value = false
  }
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    info.value = await fetchSdkPackageInfo()
  } catch {
    loadFailed.value = true
  }
})
</script>
