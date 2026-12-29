<template>
  <AppShell>
    <main id="shield-operator-alerts-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('alerts.backToNodes') }}</RouterLink>
      </p>
      <p v-if="thresholds" class="hint">{{ t('alerts.thresholdsHint') }}</p>
      <p class="actions">
        <button type="button" :disabled="testingWebhook || !webhookConfigured" @click="onWebhookTest">
          {{ t('alerts.webhookTest') }}
        </button>
        <span v-if="!webhookConfigured" class="hint">{{ t('alerts.webhookNotConfigured') }}</span>
      </p>
      <table v-if="alerts.length" class="list">
        <thead>
          <tr>
            <th>{{ t('alerts.kind') }}</th>
            <th>{{ t('alerts.detail') }}</th>
            <th>{{ t('alerts.when') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(a, i) in alerts" :key="i">
            <td>{{ kindLabel(a.kind) }}</td>
            <td>{{ detailLine(a) }}</td>
            <td>{{ formatTime(a.occurredAt) }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="!loading" class="hint">{{ t('alerts.empty') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  fetchBranding,
  fetchOperatorAlerts,
  postOperatorAlertsWebhookTest,
  type OperatorAlert,
} from '../api/client'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const alerts = ref<OperatorAlert[]>([])
const thresholds = ref<{ nodeOfflineAfter: string; instanceExpireWarn: string } | null>(null)
const loading = ref(true)
const error = ref('')
const webhookConfigured = ref(false)
const testingWebhook = ref(false)

function kindLabel(kind: string) {
  const key = `alerts.kinds.${kind.replace('.', '_')}`
  const translated = t(key)
  return translated === key ? kind : translated
}

function detailLine(a: OperatorAlert) {
  if (a.kind === 'node.offline') {
    return a.nodeName ?? a.summary
  }
  if (a.kind === 'instance.expiring') {
    const email = a.customerEmail ? ` (${a.customerEmail})` : ''
    return `${a.instanceName ?? a.summary}${email}`
  }
  return a.summary
}

function formatTime(iso: string) {
  try {
    return new Date(iso).toLocaleString()
  } catch {
    return iso
  }
}

onMounted(async () => {
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = `${t('alerts.nav')} · ${title.value}`
  } catch {
    title.value = t('alerts.nav')
  }
  try {
    const data = await fetchOperatorAlerts()
    alerts.value = data.items
    thresholds.value = data.thresholds
    webhookConfigured.value = data.webhookConfigured
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.push('/login')
      return
    }
    if (e instanceof Error && e.message === 'forbidden') {
      await router.push('/instances')
      return
    }
    error.value = t('alerts.loadFailed')
  } finally {
    loading.value = false
  }
})

async function onWebhookTest() {
  testingWebhook.value = true
  error.value = ''
  try {
    await postOperatorAlertsWebhookTest()
    window.alert(t('alerts.webhookTestOk'))
  } catch {
    error.value = t('alerts.webhookTestFailed')
  } finally {
    testingWebhook.value = false
  }
}
</script>

<style scoped>
.list {
  width: 100%;
  border-collapse: collapse;
}
.list th,
.list td {
  border: 1px solid var(--border, #ccc);
  padding: 0.35rem 0.5rem;
  text-align: left;
}
.hint {
  color: var(--muted, #666);
  font-size: 0.9rem;
}
.error {
  color: var(--danger, #b00);
}
</style>