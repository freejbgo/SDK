<template>
  <AppShell>
    <main id="shield-sdk-download-page" class="page">
      <p>
        <RouterLink v-if="isOperator" to="/operator/nodes">{{ t('sdkDownload.backOperator') }}</RouterLink>
        <RouterLink v-else to="/instances">{{ t('sdkDownload.backCustomer') }}</RouterLink>
      </p>
      <h1>{{ t('sdkDownload.title') }}</h1>
      <p class="intro">{{ t('sdkDownload.intro') }}</p>
      <p class="intro hint">{{ t('sdkDownload.introDoc') }}</p>
      <section v-if="info" class="meta">
        <p>
          <strong>{{ t('sdkDownload.version') }}:</strong> {{ info.version }}
        </p>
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
          <code>{{ sessionUrl }}</code>
        </p>
        <p v-if="instanceId" class="hint">
          {{ t('sdkDownload.instanceHint') }}: <code>{{ instanceId }}</code>
        </p>
        <button type="button" :disabled="downloading" @click="onDownload">
          {{ downloading ? t('sdkDownload.downloading') : t('sdkDownload.download') }}
        </button>
      </section>
      <p v-else-if="loadFailed" class="error">{{ t('sdkDownload.unavailable') }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { downloadSdkPackage, fetchSdkPackageInfo, type SdkPackageInfo } from '../api/client'
import { readRole, readToken } from '../auth/session'
import { controlInstallUrl } from '../controlInstallUrl'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()

const info = ref<SdkPackageInfo | null>(null)
const loadFailed = ref(false)
const downloading = ref(false)

const isOperator = computed(() => readRole() === 'operator')
const instanceId = computed(() => {
  const q = route.query.instanceId
  return typeof q === 'string' && q.length > 0 ? q : ''
})

const sessionUrl = computed(() => {
  const base = controlInstallUrl(window.location)
  return `${base}/v1/session`
})

function formatSize(bytes: number) {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`
}

async function onDownload() {
  downloading.value = true
  try {
    const blob = await downloadSdkPackage()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = info.value?.filename ?? 'shield-sdk.zip'
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    loadFailed.value = true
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

<style scoped>
.page {
  max-width: 42rem;
  padding: 1rem;
  font-family: system-ui, sans-serif;
}
.intro {
  color: #444;
}
.meta .sha {
  word-break: break-all;
  font-size: 0.9rem;
}
.hint code {
  font-size: 0.9rem;
}
.error {
  color: #a00;
}
button {
  margin-top: 1rem;
  cursor: pointer;
}
</style>