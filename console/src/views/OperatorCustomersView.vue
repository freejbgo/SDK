<template>
  <AppShell>
    <main id="shield-operator-customers-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('customers.backToNodes') }}</RouterLink>
        ·
        <RouterLink to="/operator/instances">{{ t('operatorInstances.viewInstances') }}</RouterLink>
      </p>
      <table v-if="customers.length" class="list">
        <thead>
          <tr>
            <th>{{ t('customers.email') }}</th>
            <th>{{ t('customers.status') }}</th>
            <th>{{ t('customers.instanceCount') }}</th>
            <th>{{ t('customers.createdAt') }}</th>
            <th>{{ t('customers.newInstanceDefaults') }}</th>
            <th>{{ t('customers.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in customers" :key="c.id">
            <td>{{ c.email }}</td>
            <td>{{ c.status === 'frozen' ? t('customers.statusFrozen') : t('customers.statusActive') }}</td>
            <td>{{ c.instanceCount }}</td>
            <td>{{ c.createdAt }}</td>
            <td>{{ defaultsLabel(c) }}</td>
            <td>
              <button
                v-if="c.status === 'active'"
                type="button"
                :disabled="busyId === c.id"
                @click="onImpersonate(c)"
              >
                {{ t('customers.impersonate') }}
              </button>
              <button
                type="button"
                :disabled="busyId === c.id"
                @click="onCreateInstance(c)"
              >
                {{ t('customers.createInstance') }}
              </button>
              <button
                type="button"
                :disabled="busyId === c.id"
                @click="onEditDefaults(c)"
              >
                {{ t('customers.editDefaults') }}
              </button>
              <button
                v-if="hasCustomDefaults(c)"
                type="button"
                :disabled="busyId === c.id"
                @click="onClearDefaults(c.id)"
              >
                {{ t('customers.clearDefaults') }}
              </button>
              <button
                v-if="c.status === 'active'"
                type="button"
                :disabled="busyId === c.id"
                @click="onFreeze(c.id)"
              >
                {{ t('customers.freeze') }}
              </button>
              <button
                v-else
                type="button"
                :disabled="busyId === c.id"
                @click="onUnfreeze(c.id)"
              >
                {{ t('customers.unfreeze') }}
              </button>
              <button
                type="button"
                :disabled="busyId === c.id"
                @click="onResetPassword(c.id, c.email)"
              >
                {{ t('customers.resetPassword') }}
              </button>
              <button
                type="button"
                :disabled="busyId === c.id"
                @click="onDelete(c.id, c.email)"
              >
                {{ t('customers.delete') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="hint">{{ t('customers.empty') }}</p>
      <button
        v-if="nextCursor"
        type="button"
        :disabled="loadingMore"
        class="load-more"
        @click="onLoadMore"
      >
        {{ t('customers.loadMore') }}
      </button>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  clearOperatorCustomerNewInstanceDefaults,
  createOperatorCustomerInstance,
  deleteOperatorCustomer,
  fetchBranding,
  impersonateOperatorCustomer,
  listOperatorCustomers,
  patchOperatorCustomerNewInstanceDefaults,
  patchOperatorCustomerStatus,
  resetOperatorCustomerPassword,
  type OperatorCustomer,
} from '../api/client'
import { beginImpersonation, readRole, readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const customers = ref<OperatorCustomer[]>([])
const nextCursor = ref('')
const loadingMore = ref(false)
const busyId = ref('')

function hasCustomDefaults(c: OperatorCustomer): boolean {
  const d = c.newInstanceDefaults
  return (
    d.trialDays != null ||
    d.deviceLimit != null ||
    d.concurrencyLimit != null ||
    d.bandwidthMbps != null
  )
}

function defaultsLabel(c: OperatorCustomer): string {
  if (!hasCustomDefaults(c)) {
    return t('customers.defaultsGlobal')
  }
  const d = c.newInstanceDefaults
  return t('customers.defaultsCustom', {
    days: d.trialDays ?? '—',
    devices: d.deviceLimit ?? '—',
    concurrency: d.concurrencyLimit ?? '—',
    bandwidth: d.bandwidthMbps ?? '—',
  })
}

async function loadCustomers(reset: boolean) {
  const data = await listOperatorCustomers(reset ? undefined : nextCursor.value || undefined)
  if (reset) {
    customers.value = data.items
  } else {
    customers.value = [...customers.value, ...data.items]
  }
  nextCursor.value = data.nextCursor
}

async function reload() {
  nextCursor.value = ''
  await loadCustomers(true)
}

async function onLoadMore() {
  if (loadingMore.value || !nextCursor.value) {
    return
  }
  loadingMore.value = true
  try {
    await loadCustomers(false)
  } finally {
    loadingMore.value = false
  }
}

async function onEditDefaults(c: OperatorCustomer) {
  const d = c.newInstanceDefaults
  const days = window.prompt(t('customers.promptTrialDays'), String(d.trialDays ?? 7))
  if (days === null) {
    return
  }
  const devices = window.prompt(t('customers.promptDeviceLimit'), String(d.deviceLimit ?? 10))
  if (devices === null) {
    return
  }
  const concurrency = window.prompt(
    t('customers.promptConcurrency'),
    String(d.concurrencyLimit ?? 100),
  )
  if (concurrency === null) {
    return
  }
  const bandwidth = window.prompt(
    t('customers.promptBandwidth'),
    String(d.bandwidthMbps ?? 10),
  )
  if (bandwidth === null) {
    return
  }
  const trialDays = Number(days)
  const deviceLimit = Number(devices)
  const concurrencyLimit = Number(concurrency)
  const bandwidthMbps = Number(bandwidth)
  if (
    !Number.isInteger(trialDays) ||
    trialDays < 1 ||
    !Number.isInteger(deviceLimit) ||
    deviceLimit < 1 ||
    !Number.isInteger(concurrencyLimit) ||
    concurrencyLimit < 1 ||
    !Number.isInteger(bandwidthMbps) ||
    bandwidthMbps < 1
  ) {
    window.alert(t('customers.defaultsInvalid'))
    return
  }
  busyId.value = c.id
  try {
    await patchOperatorCustomerNewInstanceDefaults(c.id, {
      trialDays,
      deviceLimit,
      concurrencyLimit,
      bandwidthMbps,
    })
    await reload()
  } finally {
    busyId.value = ''
  }
}

async function onImpersonate(c: OperatorCustomer) {
  if (busyId.value) {
    return
  }
  const operatorToken = readToken()
  const operatorRole = readRole()
  if (!operatorToken || operatorRole !== 'operator') {
    return
  }
  busyId.value = c.id
  try {
    const out = await impersonateOperatorCustomer(c.id)
    beginImpersonation(operatorToken, operatorRole, out.token, out.email)
    await router.push('/instances')
  } catch {
    window.alert(t('customers.impersonateFailed'))
  } finally {
    busyId.value = ''
  }
}

async function onCreateInstance(c: OperatorCustomer) {
  const name = window.prompt(t('customers.createInstancePrompt'), '')
  if (name === null || !name.trim()) {
    return
  }
  busyId.value = c.id
  try {
    await createOperatorCustomerInstance(c.id, name.trim())
    await reload()
  } catch {
    window.alert(t('customers.createInstanceFailed'))
  } finally {
    busyId.value = ''
  }
}

async function onClearDefaults(id: string) {
  if (!window.confirm(t('customers.clearDefaultsConfirm'))) {
    return
  }
  busyId.value = id
  try {
    await clearOperatorCustomerNewInstanceDefaults(id)
    await reload()
  } finally {
    busyId.value = ''
  }
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = branding.operatorConsoleTitle ?? branding.productName
  } catch {
    title.value = 'Customers'
  }
  try {
    nextCursor.value = ''
    await loadCustomers(true)
  } catch {
    customers.value = []
    nextCursor.value = ''
  }
})

async function onFreeze(id: string) {
  busyId.value = id
  try {
    await patchOperatorCustomerStatus(id, 'frozen')
    await reload()
  } finally {
    busyId.value = ''
  }
}

async function onUnfreeze(id: string) {
  busyId.value = id
  try {
    await patchOperatorCustomerStatus(id, 'active')
    await reload()
  } finally {
    busyId.value = ''
  }
}

async function onResetPassword(id: string, email: string) {
  const pw = window.prompt(t('customers.promptNewPassword', { email }))
  if (pw === null) {
    return
  }
  if (pw.length < 8) {
    window.alert(t('customers.passwordTooShort'))
    return
  }
  busyId.value = id
  try {
    await resetOperatorCustomerPassword(id, pw)
    window.alert(t('customers.resetPasswordDone'))
  } catch {
    window.alert(t('customers.resetPasswordFailed'))
  } finally {
    busyId.value = ''
  }
}

async function onDelete(id: string, email: string) {
  if (!window.confirm(t('customers.deleteConfirm', { email }))) {
    return
  }
  busyId.value = id
  try {
    await deleteOperatorCustomer(id)
    await reload()
  } finally {
    busyId.value = ''
  }
}
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.list {
  border-collapse: collapse;
  margin-top: 1rem;
}
.list th,
.list td {
  border: 1px solid #ccc;
  padding: 0.5rem;
}
.hint {
  color: #666;
  margin-top: 1rem;
}
.load-more {
  margin-top: 1rem;
}
</style>