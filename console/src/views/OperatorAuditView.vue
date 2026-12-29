<template>
  <AppShell>
    <main id="shield-operator-audit-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('audit.backToNodes') }}</RouterLink>
      </p>
      <table v-if="events.length" class="list">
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
            <td>{{ formatTime(ev.createdAt) }}</td>
            <td>{{ actionLabel(ev.action) }}</td>
            <td>{{ ev.targetType }} / {{ ev.targetId }}</td>
            <td class="detail">{{ detailText(ev.detail) }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="!loading" class="hint">{{ t('audit.empty') }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import { fetchBranding, fetchOperatorAudit, type OperatorAuditEvent } from '../api/client'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const events = ref<OperatorAuditEvent[]>([])
const loading = ref(true)
const error = ref('')

function formatTime(iso: string) {
  try {
    return new Date(iso).toLocaleString()
  } catch {
    return iso
  }
}

function actionLabel(action: string) {
  const parts = action.split('.')
  if (parts.length === 2) {
    const key = `audit.actions.${parts[0]}.${parts[1]}`
    const translated = t(key)
    if (translated !== key) {
      return translated
    }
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
  } catch {
    title.value = t('audit.nav')
  }
  try {
    const data = await fetchOperatorAudit(200)
    events.value = data.items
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
  vertical-align: top;
}
.detail {
  font-family: ui-monospace, monospace;
  font-size: 0.85rem;
  max-width: 28rem;
  word-break: break-all;
}
.hint {
  color: var(--muted, #666);
}
.error {
  color: var(--danger, #b00);
}
</style>