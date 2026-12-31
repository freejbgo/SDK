<template>
  <AppShell>
    <main id="shield-operator-audit-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <div v-if="events.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('audit.time') }}</th>
            <th>{{ t('audit.action') }}</th>
            <th>{{ t('audit.target') }}</th>
            <th>{{ t('audit.detail') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="ev in events" :key="ev.id">
            <td :title="ev.createdAt">{{ formatAt(ev.createdAt) }}</td>
            <td>{{ actionLabel(ev.action) }}</td>
            <td>{{ ev.targetType }} / {{ ev.targetId }}</td>
            <td class="detail">{{ detailText(ev.detail) }}</td>
          </tr>
        </tbody>
      </table>
      </div>
      <p v-else-if="!loading" class="hint">{{ t('audit.empty') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { fetchBranding, fetchOperatorAudit, type OperatorAuditEvent } from '../api/client'
import AppShell from '../components/AppShell.vue'
import { useBrandingTimeFormat } from '../composables/useBrandingTimeFormat'

const { t } = useI18n()
const { formatAt, setTimezone } = useBrandingTimeFormat()
const router = useRouter()

const title = ref('')
const events = ref<OperatorAuditEvent[]>([])
const loading = ref(true)
const error = ref('')

function actionLabel(action: string) {
  const key = `audit.actions.${action}`
  const translated = t(key)
  if (translated !== key) {
    return translated
  }
  return action
}

function detailText(detail: unknown) {
  if (detail == null) {
    return '—'
  }
  if (typeof detail === 'object' && detail !== null && Object.keys(detail as object).length === 0) {
    return '—'
  }
  try {
    return JSON.stringify(detail)
  } catch {
    return String(detail)
  }
}

onMounted(async () => {
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = `${t('audit.nav')} · ${title.value}`
    setTimezone(branding.timezone)
  } catch {
    title.value = t('audit.nav')
  }
  try {
    const data = await fetchOperatorAudit(200)
    events.value = data.items ?? []
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.push('/login')
      return
    }
    if (e instanceof Error && e.message === 'forbidden') {
      await router.push('/instances')
      return
    }
    error.value = t('audit.loadFailed')
  } finally {
    loading.value = false
  }
})
</script>
