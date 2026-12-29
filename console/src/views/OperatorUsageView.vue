<template>
  <AppShell>
    <main id="shield-operator-usage-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('usage.backToNodes') }}</RouterLink>
        ·
        <RouterLink to="/operator/instances">{{ t('operatorInstances.viewInstances') }}</RouterLink>
      </p>
      <section v-if="summary" class="summary">
        <p>{{ t('usage.summaryInstances', { n: summary.instanceCount }) }}</p>
        <p>{{ t('usage.summarySessions', { n: summary.activeSessions }) }}</p>
        <p class="hint">{{ t('usage.bandwidthPlaceholder') }}</p>
        <button type="button" :disabled="exporting" @click="onExport">
          {{ t('usage.exportCsv') }}
        </button>
      </section>
      <table v-if="rows.length" class="list">
        <thead>
          <tr>
            <th>{{ t('usage.customerEmail') }}</th>
            <th>{{ t('usage.instanceName') }}</th>
            <th>{{ t('usage.status') }}</th>
            <th>{{ t('usage.activeSessions') }}</th>
            <th>{{ t('usage.deviceLimit') }}</th>
            <th>{{ t('usage.concurrencyLimit') }}</th>
            <th>{{ t('usage.bandwidthMbps') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.instanceId">
            <td>{{ row.customerEmail }}</td>
            <td>{{ row.instanceName }}</td>
            <td>{{ row.status }}</td>
            <td>{{ row.activeSessions }}</td>
            <td>{{ row.deviceLimit }}</td>
            <td>{{ row.concurrencyLimit }}</td>
            <td>{{ row.bandwidthMbps }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="!loading" class="hint">{{ t('usage.empty') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  downloadOperatorUsageCsv,
  fetchBranding,
  fetchOperatorUsage,
  type OperatorUsageRow,
  type OperatorUsageSummary,
} from '../api/client'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const summary = ref<OperatorUsageSummary | null>(null)
const rows = ref<OperatorUsageRow[]>([])
const loading = ref(true)
const exporting = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await fetchOperatorUsage()
    summary.value = data.summary
    rows.value = data.items
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.push('/login')
      return
    }
    if (e instanceof Error && e.message === 'forbidden') {
      await router.push('/instances')
      return
    }
    error.value = t('usage.loadFailed')
  } finally {
    loading.value = false
  }
}

async function onExport() {
  exporting.value = true
  error.value = ''
  try {
    await downloadOperatorUsageCsv()
  } catch {
    error.value = t('usage.exportFailed')
  } finally {
    exporting.value = false
  }
}

onMounted(async () => {
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = `${t('usage.nav')} · ${title.value}`
  } catch {
    title.value = t('usage.nav')
  }
  await load()
})
</script>

<style scoped>
.summary {
  margin-bottom: 1rem;
}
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