<template>
  <AppShell>
    <main id="shield-operator-alerts-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <p v-if="thresholds" class="hint">{{ t('alerts.thresholdsHint') }}</p>
      <p class="actions">
        <button type="button" :disabled="testingWebhook || !webhookConfigured" @click="onWebhookTest">
          {{ t('alerts.webhookTest') }}
        </button>
        <span v-if="!webhookConfigured" class="hint">{{ t('alerts.webhookNotConfigured') }}</span>
      </p>
      <div v-if="alerts.length" class="table-wrap">
      <table class="list">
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
            <td>
              <template v-if="a.kind === 'instance.expiring'">
                {{ a.instanceName ?? a.summary }}
                <template v-if="customerLoginLabel(a.customerLoginName, a.customerEmail ?? '')">
                  —
                  {{ customerLoginLabel(a.customerLoginName, a.customerEmail ?? '') }}
                  <span
                    v-if="a.customerLoginName && a.customerEmail"
                    class="muted-email"
                  >
                    ({{ a.customerEmail }})
                  </span>
                </template>
              </template>
              <template v-else>{{ detailLine(a) }}</template>
            </td>
            <td :title="a.occurredAt">{{ formatAt(a.occurredAt) }}</td>
          </tr>
        </tbody>
      </table>
      </div>
      <p v-else-if="!loading" class="hint">{{ t('alerts.empty') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  fetchBranding,
  fetchOperatorAlerts,
  postOperatorAlertsWebhookTest,
  type OperatorAlert,
} from '../api/client'
import AppShell from '../components/AppShell.vue'
import { customerLoginLabel } from '../utils/customerDisplay'
import { useBrandingTimeFormat } from '../composables/useBrandingTimeFormat'

const { t } = useI18n()
const { formatAt, setTimezone } = useBrandingTimeFormat()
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
  return a.summary
}

onMounted(async () => {
  try {
    const branding = await fetchBranding()
    setTimezone(branding.timezone)
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = `${t('alerts.nav')} · ${title.value}`
  } catch {
    title.value = t('alerts.nav')
  }
  try {
    const data = await fetchOperatorAlerts()
    alerts.value = data.items ?? []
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
  } catch (e) {
    if (e instanceof Error && e.message === 'webhook_not_configured') {
      error.value = t('alerts.webhookNotConfigured')
    } else {
      error.value = t('alerts.webhookTestFailed')
    }
  } finally {
    testingWebhook.value = false
  }
}
</script>
