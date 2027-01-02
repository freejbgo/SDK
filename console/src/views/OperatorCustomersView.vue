<template>
  <AppShell>
    <main id="shield-operator-customers-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <section class="panel">
        <h2 class="panel-title">{{ t('customers.createAccountHeading') }}</h2>
        <p class="hint">{{ t('customers.createAccountHint') }}</p>
        <form class="create-inline" @submit.prevent="onCreateAccount">
          <label>
            <span>{{ t('customers.loginName') }}</span>
            <input
              v-model="createLoginName"
              type="text"
              required
              autocomplete="off"
              minlength="3"
              maxlength="32"
              pattern="[a-zA-Z0-9_]+"
            />
          </label>
          <label>
            <span>{{ t('customers.email') }}</span>
            <input v-model="createEmail" type="email" required autocomplete="off" />
          </label>
          <label>
            <span>{{ t('customers.createPassword') }}</span>
            <input
              v-model="createPassword"
              type="password"
              required
              minlength="8"
              maxlength="72"
              autocomplete="new-password"
            />
          </label>
          <button type="submit" :disabled="creatingAccount">{{ t('customers.createAccountSubmit') }}</button>
        </form>
        <p v-if="createError === 'login_name_taken'" class="error">{{ t('customers.createLoginNameTaken') }}</p>
        <p v-else-if="createError === 'email_taken'" class="error">{{ t('customers.createEmailTaken') }}</p>
        <p v-else-if="createError" class="error">{{ t('customers.createAccountFailed') }}</p>
      </section>
      <p v-if="actionError" class="error">{{ actionError }}</p>
      <p v-if="listLoadError" class="error">{{ listLoadError }}</p>
      <div v-if="customers.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('customers.loginName') }}</th>
            <th>{{ t('customers.email') }}</th>
            <th>{{ t('customers.status') }}</th>
            <th>{{ t('customers.instancesQuota') }}</th>
            <th>{{ t('customers.createdAt') }}</th>
            <th>{{ t('customers.newInstanceDefaults') }}</th>
            <th>{{ t('customers.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in customers" :key="c.id">
            <td>{{ c.loginName }}</td>
            <td>{{ c.email }}</td>
            <td>{{ c.status === 'frozen' ? t('customers.statusFrozen') : t('customers.statusActive') }}</td>
            <td>{{ instanceQuotaLabel(c) }}</td>
            <td :title="c.createdAt">{{ formatAt(c.createdAt) }}</td>
            <td>{{ defaultsLabel(c) }}</td>
            <td class="actions">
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
                @click="onEditInstanceLimit(c)"
              >
                {{ t('customers.editInstanceLimit') }}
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
      </div>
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
import { useRouter } from 'vue-router'
import {
  clearOperatorCustomerMaxInstances,
  clearOperatorCustomerNewInstanceDefaults,
  createOperatorCustomer,
  createOperatorCustomerInstance,
  deleteOperatorCustomer,
  fetchBranding,
  impersonateOperatorCustomer,
  listOperatorCustomers,
  patchOperatorCustomerMaxInstances,
  patchOperatorCustomerNewInstanceDefaults,
  patchOperatorCustomerStatus,
  resetOperatorCustomerPassword,
  type OperatorCustomer,
} from '../api/client'
import { beginImpersonation, readRole, readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { useBrandingTimeFormat } from '../composables/useBrandingTimeFormat'

const { t } = useI18n()
const router = useRouter()
const { formatAt, setTimezone } = useBrandingTimeFormat()

const title = ref('')
const customers = ref<OperatorCustomer[]>([])
const nextCursor = ref('')
const loadingMore = ref(false)
const busyId = ref('')
const createLoginName = ref('')
const createEmail = ref('')
const createPassword = ref('')
const creatingAccount = ref(false)
const createError = ref('')
const actionError = ref('')
const listLoadError = ref('')

function showCustomerActionError(e: unknown) {
  if (e instanceof Error && e.message === 'max_instances_below_usage') {
    window.alert(t('customers.maxInstancesBelowUsage'))
    return
  }
  if (e instanceof Error && e.message === 'invalid_body') {
    actionError.value = t('customers.defaultsInvalid')
    return
  }
  if (e instanceof Error && e.message === 'not_found') {
    actionError.value = t('customers.actionNotFound')
    return
  }
  actionError.value = t('customers.actionFailed')
}

async function onCreateAccount() {
  if (creatingAccount.value) {
    return
  }
  creatingAccount.value = true
  createError.value = ''
  try {
    await createOperatorCustomer(
      createLoginName.value.trim().toLowerCase(),
      createEmail.value.trim(),
      createPassword.value,
    )
    createLoginName.value = ''
    createEmail.value = ''
    createPassword.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'login_name_taken') {
      createError.value = 'login_name_taken'
    } else if (e instanceof Error && e.message === 'email_taken') {
      createError.value = 'email_taken'
    } else {
      createError.value = 'failed'
    }
    creatingAccount.value = false
    return
  }
  creatingAccount.value = false
  await reload()
}

function instanceQuotaLabel(c: OperatorCustomer): string {
  const limit = c.instanceLimit > 0 ? c.instanceLimit : '—'
  return t('customers.instancesQuotaValue', { count: c.instanceCount, limit })
}

function hasCustomDefaults(c: OperatorCustomer): boolean {
  const d = c.newInstanceDefaults
  return d.trialDays != null || d.deviceLimit != null || d.bandwidthMbps != null
}

function defaultsLabel(c: OperatorCustomer): string {
  if (!hasCustomDefaults(c)) {
    return t('customers.defaultsGlobal')
  }
  const d = c.newInstanceDefaults
  return t('customers.defaultsCustom', {
    days: d.trialDays ?? '—',
    devices: d.deviceLimit ?? '—',
    bandwidth: d.bandwidthMbps ?? '—',
  })
}

async function onEditInstanceLimit(c: OperatorCustomer) {
  const custom = c.maxInstances != null
  const promptVal = custom ? String(c.maxInstances) : String(c.instanceLimit)
  const raw = window.prompt(t('customers.promptMaxInstances'), promptVal)
  if (raw === null) {
    return
  }
  const trimmed = raw.trim()
  if (trimmed === '' || trimmed === '-') {
    if (!custom) {
      return
    }
    if (!window.confirm(t('customers.clearMaxInstancesConfirm'))) {
      return
    }
    busyId.value = c.id
    actionError.value = ''
    try {
      await clearOperatorCustomerMaxInstances(c.id)
    } catch (e) {
      showCustomerActionError(e)
      busyId.value = ''
      return
    }
    busyId.value = ''
    await reload()
    return
  }
  const maxInstances = Number(trimmed)
  if (!Number.isInteger(maxInstances) || maxInstances < 1) {
    window.alert(t('customers.maxInstancesInvalid'))
    return
  }
  busyId.value = c.id
  actionError.value = ''
  try {
    await patchOperatorCustomerMaxInstances(c.id, maxInstances)
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
}

async function loadCustomers(reset: boolean) {
  const data = await listOperatorCustomers(reset ? undefined : nextCursor.value || undefined)
  if (reset) {
    customers.value = data.items
  } else {
    customers.value = [...customers.value, ...data.items]
  }
  nextCursor.value = data.nextCursor
  listLoadError.value = ''
}

async function reload() {
  nextCursor.value = ''
  try {
    await loadCustomers(true)
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return
    }
    listLoadError.value = t('customers.loadFailed')
  }
}

async function onLoadMore() {
  if (loadingMore.value || !nextCursor.value) {
    return
  }
  loadingMore.value = true
  actionError.value = ''
  try {
    await loadCustomers(false)
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return
    }
    actionError.value = t('customers.loadMoreFailed')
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
  const bandwidth = window.prompt(
    t('customers.promptBandwidth'),
    String(d.bandwidthMbps ?? 10),
  )
  if (bandwidth === null) {
    return
  }
  const trialDays = Number(days)
  const deviceLimit = Number(devices)
  const bandwidthMbps = Number(bandwidth)
  if (
    !Number.isInteger(trialDays) ||
    trialDays < 1 ||
    !Number.isInteger(deviceLimit) ||
    deviceLimit < 1 ||
    !Number.isInteger(bandwidthMbps) ||
    bandwidthMbps < 1
  ) {
    window.alert(t('customers.defaultsInvalid'))
    return
  }
  busyId.value = c.id
  actionError.value = ''
  try {
    await patchOperatorCustomerNewInstanceDefaults(c.id, {
      trialDays,
      deviceLimit,
      bandwidthMbps,
    })
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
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
  } catch (e) {
    if (e instanceof Error && e.message === 'instance_cap_reached') {
      window.alert(t('customers.createInstanceCapReached'))
    } else if (e instanceof Error && e.message === 'name_taken') {
      window.alert(t('instances.nameTaken'))
    } else {
      window.alert(t('customers.createInstanceFailed'))
    }
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
}

async function onClearDefaults(id: string) {
  if (!window.confirm(t('customers.clearDefaultsConfirm'))) {
    return
  }
  busyId.value = id
  actionError.value = ''
  try {
    await clearOperatorCustomerNewInstanceDefaults(id)
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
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
    setTimezone(branding.timezone)
  } catch {
    title.value = 'Customers'
  }
  try {
    nextCursor.value = ''
    await loadCustomers(true)
    listLoadError.value = ''
  } catch {
    customers.value = []
    nextCursor.value = ''
    listLoadError.value = t('customers.loadFailed')
  }
})

async function onFreeze(id: string) {
  busyId.value = id
  actionError.value = ''
  try {
    await patchOperatorCustomerStatus(id, 'frozen')
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
}

async function onUnfreeze(id: string) {
  busyId.value = id
  actionError.value = ''
  try {
    await patchOperatorCustomerStatus(id, 'active')
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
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
  actionError.value = ''
  try {
    await deleteOperatorCustomer(id)
  } catch (e) {
    showCustomerActionError(e)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reload()
}
</script>
