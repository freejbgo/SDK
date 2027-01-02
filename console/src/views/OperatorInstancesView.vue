<template>
  <AppShell>
    <main id="shield-operator-instances-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>

      <section class="panel">
      <form class="create create-inline" @submit.prevent="onCreateForCustomer">
        <label>
          <span>{{ t('operatorInstances.selectCustomer') }}</span>
          <select v-model="createCustomerId" required>
            <option disabled value="">{{ t('operatorInstances.selectCustomerPlaceholder') }}</option>
            <option v-for="c in customers" :key="c.id" :value="c.id" :title="c.email">
              {{ c.loginName }}
            </option>
          </select>
        </label>
        <label>
          <span>{{ t('instances.name') }}</span>
          <input v-model="createName" type="text" required maxlength="64" />
        </label>
        <button type="submit" :disabled="creating">{{ t('instances.create') }}</button>
      </form>
      <p v-if="createError" class="error">{{ createError }}</p>
      </section>

      <p v-if="enableError" class="error">{{ enableError }}</p>
      <p v-if="disableError" class="error">{{ disableError }}</p>
      <p v-if="deleteError" class="error">{{ deleteError }}</p>
      <p v-if="listLoadError" class="error">{{ listLoadError }}</p>

      <h2>{{ t('operatorInstances.quotasHeading') }}</h2>
      <div v-if="items.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('operatorInstances.customer') }}</th>
            <th>{{ t('operatorInstances.instanceName') }}</th>
            <th>{{ t('operatorInstances.status') }}</th>
            <th>{{ t('operatorInstances.expireAt') }}</th>
            <th :title="t('usage.deviceLimitHint')">{{ t('operatorInstances.deviceLimit') }}</th>
            <th>{{ t('operatorInstances.bandwidthMbps') }}</th>
            <th>{{ t('operatorInstances.nodeGroup') }}</th>
            <th>{{ t('operatorInstances.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="inst in items" :key="inst.id">
            <td>{{ customerLabel(inst) }}</td>
            <td>
              <RouterLink :to="`/operator/instances/${inst.id}/manage`">{{ inst.name }}</RouterLink>
            </td>
            <td>{{ statusLabel(instanceUIStatus(inst)) }}</td>
            <td :title="inst.expireAt">{{ formatInstant(inst.expireAt, timezone, locale) }}</td>
            <td>{{ inst.deviceLimit }}</td>
            <td>{{ inst.bandwidthMbps }}</td>
            <td>{{ instanceGroupLabel(inst) }}</td>
            <td class="actions">
              <button type="button" :disabled="busyId === inst.id" @click="openEdit(inst)">
                {{ t('operatorInstances.edit') }}
              </button>
              <button
                v-if="instanceShowsDisable(inst)"
                type="button"
                :disabled="busyId === inst.id"
                @click="onDisable(inst.id)"
              >
                {{ t('operatorInstances.disable') }}
              </button>
              <button
                v-else-if="instanceShowsEnable(inst)"
                type="button"
                :disabled="busyId === inst.id"
                @click="onEnable(inst.id)"
              >
                {{ t('operatorInstances.enable') }}
              </button>
              <button
                type="button"
                :disabled="busyId === inst.id"
                @click="onDelete(inst)"
              >
                {{ t('operatorInstances.delete') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      </div>

      <dialog v-if="editInst" ref="editDialog" class="edit-dialog" @cancel.prevent="closeEdit">
        <form method="dialog" @submit.prevent="onSaveEdit">
          <h3>{{ t('operatorInstances.editTitle', { name: editInst.name }) }}</h3>
          <label>
            {{ t('operatorInstances.expireAt') }}
            <input v-model="editForm.expireAtLocal" type="datetime-local" required />
          </label>
          <label>
            {{ t('operatorInstances.deviceLimit') }}
            <input v-model.number="editForm.deviceLimit" type="number" min="1" required />
          </label>
          <label>
            {{ t('operatorInstances.bandwidthMbps') }}
            <input v-model.number="editForm.bandwidthMbps" type="number" min="1" required />
          </label>
          <label>
            {{ t('operatorInstances.nodeGroup') }}
            <select v-model="editForm.nodeGroupId">
              <option value="">{{ t('nodeGroups.publicOnly') }}</option>
              <option v-for="g in dedicatedGroups" :key="g.id" :value="g.id">
                {{ g.name }}
              </option>
            </select>
          </label>
          <p v-if="editError" class="error">{{ editError }}</p>
          <p class="dialog-actions">
            <button type="button" @click="closeEdit">{{ t('operatorInstances.cancel') }}</button>
            <button type="submit" :disabled="savingEdit">{{ t('operatorInstances.save') }}</button>
          </p>
        </form>
      </dialog>

      <h2>{{ t('operatorInstances.rulesHeading') }}</h2>
      <p class="hint">{{ t('operatorInstances.rulesHint') }}</p>
      <div v-if="displayRows.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('operatorInstances.customer') }}</th>
            <th>{{ t('operatorInstances.instanceName') }}</th>
            <th>{{ t('operatorInstances.ruleName') }}</th>
            <th>{{ t('operatorInstances.originEndpoint') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in displayRows" :key="row.key">
            <td v-if="row.showInstance" :rowspan="row.rowSpan">{{ row.customer }}</td>
            <td v-if="row.showInstance" :rowspan="row.rowSpan">
              <RouterLink :to="`/operator/instances/${row.instanceId}/manage`">{{ row.name }}</RouterLink>
            </td>
            <td>{{ row.ruleName }}</td>
            <td>{{ row.originEndpoint }}</td>
          </tr>
        </tbody>
      </table>
      </div>
      <p v-else class="hint">{{ t('operatorInstances.rulesEmpty') }}</p>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  createOperatorCustomerInstance,
  deleteOperatorInstance,
  disableOperatorInstance,
  enableOperatorInstance,
  fetchBranding,
  listAllOperatorCustomers,
  listOperatorNodeGroups,
  listOperatorInstances,
  type OperatorCustomer,
  patchOperatorInstance,
  type OperatorInstance,
  type OperatorNodeGroup,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { customerLoginLabel } from '../utils/customerDisplay'
import {
  datetimeLocalValueToInstant,
  formatInstant,
  instantToDatetimeLocalValue,
} from '../utils/formatTime'

const { t, locale } = useI18n()
const router = useRouter()

const title = ref('')
const timezone = ref('UTC')
const items = ref<OperatorInstance[]>([])
const customers = ref<OperatorCustomer[]>([])
const createCustomerId = ref('')
const createName = ref('')
const creating = ref(false)
const createError = ref('')
const enableError = ref('')
const disableError = ref('')
const deleteError = ref('')
const listLoadError = ref('')
const editError = ref('')
const groups = ref<OperatorNodeGroup[]>([])
const dedicatedGroups = computed(() => groups.value.filter((g) => !g.shared))
const busyId = ref('')
const editDialog = ref<HTMLDialogElement | null>(null)
const editInst = ref<OperatorInstance | null>(null)
const savingEdit = ref(false)
const editForm = ref({
  expireAtLocal: '',
  deviceLimit: 1,
  concurrencyLimit: 1,
  bandwidthMbps: 1,
  nodeGroupId: '',
})

type DisplayRow = {
  key: string
  instanceId: string
  customer: string
  name: string
  ruleName: string
  originEndpoint: string
  showInstance: boolean
  rowSpan: number
}

function customerLabel(inst: OperatorInstance): string {
  return customerLoginLabel(inst.customerLoginName, inst.customerEmail)
}

function formatOriginEndpoint(host: string, port: number): string {
  const h = host.trim()
  if (!h) {
    return ''
  }
  if (port > 0) {
    return `${h}:${port}`
  }
  return h
}

const displayRows = computed(() => {
  const rows: DisplayRow[] = []
  for (const inst of items.value) {
    const rules = inst.rules ?? []
    const customer = customerLabel(inst)
    if (rules.length === 0) {
      rows.push({
        key: inst.id,
        instanceId: inst.id,
        customer,
        name: inst.name,
        ruleName: t('operatorInstances.noRulesYet'),
        originEndpoint: '—',
        showInstance: true,
        rowSpan: 1,
      })
      continue
    }
    for (let idx = 0; idx < rules.length; idx++) {
      const rule = rules[idx]
      const endpoint = formatOriginEndpoint(rule.originHost, rule.originPort)
      rows.push({
        key: `${inst.id}-${rule.id}`,
        instanceId: inst.id,
        customer,
        name: inst.name,
        ruleName: rule.name,
        originEndpoint: endpoint || '—',
        showInstance: idx === 0,
        rowSpan: rules.length,
      })
    }
  }
  return rows
})

function instanceGroupLabel(inst: OperatorInstance): string {
  if (!inst.nodeGroupId) {
    return t('nodeGroups.publicOnly')
  }
  const g = groups.value.find((x) => x.id === inst.nodeGroupId)
  return g?.name ?? inst.nodeGroupId
}

function instanceUIStatus(inst: OperatorInstance): string {
  return inst.displayStatus ?? inst.status
}

function instanceShowsDisable(inst: OperatorInstance): boolean {
  if (inst.status !== 'active') {
    return false
  }
  return instanceUIStatus(inst) === 'active'
}

function instanceShowsEnable(inst: OperatorInstance): boolean {
  if (inst.status === 'disabled' || inst.status === 'expired') {
    return true
  }
  if (inst.status === 'active') {
    return instanceUIStatus(inst) === 'expired'
  }
  return false
}

function statusLabel(status: string): string {
  if (status === 'disabled') {
    return t('operatorInstances.statusDisabled')
  }
  if (status === 'expired') {
    return t('operatorInstances.statusExpired')
  }
  return t('operatorInstances.statusActive')
}

async function openEdit(inst: OperatorInstance) {
  editError.value = ''
  editInst.value = inst
  const expireAt = inst.expireAt ?? ''
  editForm.value = {
    expireAtLocal: expireAt ? instantToDatetimeLocalValue(expireAt, timezone.value) : '',
    deviceLimit: inst.deviceLimit,
    concurrencyLimit: inst.concurrencyLimit,
    bandwidthMbps: inst.bandwidthMbps,
    nodeGroupId: inst.nodeGroupId ?? '',
  }
  await nextTick()
  editDialog.value?.showModal()
}

function closeEdit() {
  editDialog.value?.close()
  editInst.value = null
}

async function reload() {
  try {
    const data = await listOperatorInstances()
    items.value = data.items ?? []
    listLoadError.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return
    }
    listLoadError.value = t('operatorInstances.loadFailed')
  }
}

async function onSaveEdit() {
  if (!editInst.value || savingEdit.value) {
    return
  }
  savingEdit.value = true
  editError.value = ''
  const id = editInst.value.id
  busyId.value = id
  try {
    const expireAt = datetimeLocalValueToInstant(editForm.value.expireAtLocal, timezone.value)
    const patchBody: Parameters<typeof patchOperatorInstance>[1] = {
      expireAt,
      deviceLimit: editForm.value.deviceLimit,
      concurrencyLimit: editForm.value.deviceLimit,
      bandwidthMbps: editForm.value.bandwidthMbps,
    }
    const prevGroup = editInst.value.nodeGroupId ?? ''
    const nextGroup = editForm.value.nodeGroupId
    if (nextGroup !== prevGroup) {
      if (nextGroup === '') {
        patchBody.clearNodeGroup = true
      } else {
        patchBody.nodeGroupId = nextGroup
      }
    }
    await patchOperatorInstance(id, patchBody)
    closeEdit()
  } catch (err) {
    const code = err instanceof Error ? err.message : ''
    if (code === 'instance_cap_reached') {
      editError.value = t('instances.enableCapReached')
    } else if (code === 'invalid_body') {
      editError.value = t('operatorInstances.saveFailed')
    } else if (code === 'not_found') {
      editError.value = t('operatorInstances.deleteNotFound')
    } else {
      editError.value = t('operatorInstances.saveFailed')
    }
    return
  } finally {
    savingEdit.value = false
    busyId.value = ''
  }
  await reload()
}

async function onDisable(id: string) {
  if (busyId.value) {
    return
  }
  disableError.value = ''
  busyId.value = id
  try {
    await disableOperatorInstance(id)
  } catch (err) {
    if (err instanceof Error && err.message === 'instance_inactive') {
      disableError.value = t('instances.disableInactive')
    } else {
      disableError.value = t('operatorInstances.saveFailed')
    }
    return
  } finally {
    busyId.value = ''
  }
  await reload()
}

async function onEnable(id: string) {
  if (busyId.value) {
    return
  }
  enableError.value = ''
  busyId.value = id
  try {
    await enableOperatorInstance(id)
  } catch (err) {
    if (err instanceof Error && err.message === 'instance_cap_reached') {
      enableError.value = t('instances.enableCapReached')
    } else if (err instanceof Error && err.message === 'instance_expired') {
      enableError.value = t('instances.enableExpired')
    } else if (err instanceof Error && err.message === 'instance_inactive') {
      enableError.value = t('instances.enableInactive')
    } else {
      enableError.value = t('instances.actionFailed')
    }
    return
  } finally {
    busyId.value = ''
  }
  await reload()
}

async function onCreateForCustomer() {
  if (creating.value || !createCustomerId.value) {
    return
  }
  creating.value = true
  createError.value = ''
  try {
    await createOperatorCustomerInstance(createCustomerId.value, createName.value.trim())
    createName.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'instance_cap_reached') {
      createError.value = t('customers.createInstanceCapReached')
    } else if (e instanceof Error && e.message === 'name_taken') {
      createError.value = t('instances.nameTaken')
    } else {
      createError.value = t('operatorInstances.createFailed')
    }
    creating.value = false
    return
  }
  creating.value = false
  await reload()
}

async function onDelete(inst: OperatorInstance) {
  if (busyId.value) {
    return
  }
  if (!window.confirm(t('operatorInstances.deleteConfirm', { name: inst.name }))) {
    return
  }
  busyId.value = inst.id
  deleteError.value = ''
  try {
    await deleteOperatorInstance(inst.id)
  } catch (err) {
    if (err instanceof Error && err.message === 'not_found') {
      deleteError.value = t('operatorInstances.deleteNotFound')
    } else {
      deleteError.value = t('operatorInstances.deleteFailed')
    }
    return
  } finally {
    busyId.value = ''
  }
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
    timezone.value = branding.timezone?.trim() || 'UTC'
  } catch {
    title.value = t('operatorInstances.viewInstances')
  }
  try {
    const [groupData, customerItems] = await Promise.all([
      listOperatorNodeGroups(),
      listAllOperatorCustomers(),
    ])
    groups.value = groupData.items
    customers.value = customerItems
    await reload()
    listLoadError.value = ''
  } catch {
    items.value = []
    customers.value = []
    listLoadError.value = t('operatorInstances.loadFailed')
  }
})
</script>
