<template>
  <AppShell>
    <main id="shield-operator-instances-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('operatorInstances.backToNodes') }}</RouterLink>
        ·
        <RouterLink to="/operator/customers">{{ t('customers.nav') }}</RouterLink>
      </p>

      <form class="create" @submit.prevent="onCreateForCustomer">
        <label>
          <span>{{ t('operatorInstances.selectCustomer') }}</span>
          <select v-model="createCustomerId" required>
            <option disabled value="">{{ t('operatorInstances.selectCustomerPlaceholder') }}</option>
            <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.email }}</option>
          </select>
        </label>
        <label>
          <span>{{ t('instances.name') }}</span>
          <input v-model="createName" type="text" required maxlength="64" />
        </label>
        <button type="submit" :disabled="creating">{{ t('instances.create') }}</button>
      </form>
      <p v-if="createError" class="error">{{ t('operatorInstances.createFailed') }}</p>

      <h2>{{ t('operatorInstances.quotasHeading') }}</h2>
      <table v-if="items.length" class="list">
        <thead>
          <tr>
            <th>{{ t('operatorInstances.customerEmail') }}</th>
            <th>{{ t('operatorInstances.instanceName') }}</th>
            <th>{{ t('operatorInstances.status') }}</th>
            <th>{{ t('operatorInstances.expireAt') }}</th>
            <th>{{ t('operatorInstances.deviceLimit') }}</th>
            <th>{{ t('operatorInstances.concurrencyLimit') }}</th>
            <th>{{ t('operatorInstances.bandwidthMbps') }}</th>
            <th>{{ t('operatorInstances.nodeGroup') }}</th>
            <th>{{ t('operatorInstances.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="inst in items" :key="inst.id">
            <td>{{ inst.customerEmail }}</td>
            <td>
              <RouterLink :to="`/operator/instances/${inst.id}/manage`">{{ inst.name }}</RouterLink>
            </td>
            <td>{{ statusLabel(inst.status) }}</td>
            <td>{{ formatInstant(inst.expireAt, timezone, locale) }}</td>
            <td>{{ inst.deviceLimit }}</td>
            <td>{{ inst.concurrencyLimit }}</td>
            <td>{{ inst.bandwidthMbps }}</td>
            <td>{{ instanceGroupLabel(inst) }}</td>
            <td class="actions">
              <button type="button" :disabled="busyId === inst.id" @click="openEdit(inst)">
                {{ t('operatorInstances.edit') }}
              </button>
              <button
                v-if="inst.status === 'active'"
                type="button"
                :disabled="busyId === inst.id"
                @click="onDisable(inst.id)"
              >
                {{ t('operatorInstances.disable') }}
              </button>
              <button
                v-else-if="inst.status === 'disabled'"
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

      <dialog v-if="editInst" ref="editDialog" class="edit-dialog" open @cancel.prevent="closeEdit">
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
            {{ t('operatorInstances.concurrencyLimit') }}
            <input v-model.number="editForm.concurrencyLimit" type="number" min="1" required />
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
          <p class="dialog-actions">
            <button type="button" @click="closeEdit">{{ t('operatorInstances.cancel') }}</button>
            <button type="submit" :disabled="savingEdit">{{ t('operatorInstances.save') }}</button>
          </p>
        </form>
      </dialog>

      <h2>{{ t('operatorInstances.rulesHeading') }}</h2>
      <table v-if="displayRows.length" class="list">
        <thead>
          <tr>
            <th>{{ t('operatorInstances.customerEmail') }}</th>
            <th>{{ t('operatorInstances.instanceName') }}</th>
            <th>{{ t('operatorInstances.originHost') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in displayRows" :key="row.key">
            <td v-if="row.showInstance" :rowspan="row.rowSpan">{{ row.email }}</td>
            <td v-if="row.showInstance" :rowspan="row.rowSpan">{{ row.name }}</td>
            <td>{{ row.originHost }}</td>
          </tr>
        </tbody>
      </table>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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
import { formatInstant } from '../utils/formatTime'

const { t, locale } = useI18n()
const router = useRouter()

const title = ref('')
const timezone = ref('UTC')
const items = ref<OperatorInstance[]>([])
const customers = ref<OperatorCustomer[]>([])
const createCustomerId = ref('')
const createName = ref('')
const creating = ref(false)
const createError = ref(false)
const groups = ref<OperatorNodeGroup[]>([])
const dedicatedGroups = computed(() => groups.value.filter((g) => !g.shared))
const busyId = ref('')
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
  email: string
  name: string
  originHost: string
  showInstance: boolean
  rowSpan: number
}

const displayRows = computed(() => {
  const rows: DisplayRow[] = []
  for (const inst of items.value) {
    if (inst.rules.length === 0) {
      rows.push({
        key: inst.id,
        email: inst.customerEmail,
        name: inst.name,
        originHost: '',
        showInstance: true,
        rowSpan: 1,
      })
      continue
    }
    for (let idx = 0; idx < inst.rules.length; idx++) {
      const rule = inst.rules[idx]
      rows.push({
        key: `${inst.id}-${rule.id}`,
        email: inst.customerEmail,
        name: inst.name,
        originHost: rule.originHost,
        showInstance: idx === 0,
        rowSpan: inst.rules.length,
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

function statusLabel(status: string): string {
  if (status === 'disabled') {
    return t('operatorInstances.statusDisabled')
  }
  if (status === 'expired') {
    return t('operatorInstances.statusExpired')
  }
  return t('operatorInstances.statusActive')
}

function openEdit(inst: OperatorInstance) {
  editInst.value = inst
  editForm.value = {
    expireAtLocal: inst.expireAt.length >= 16 ? inst.expireAt.slice(0, 16) : inst.expireAt,
    deviceLimit: inst.deviceLimit,
    concurrencyLimit: inst.concurrencyLimit,
    bandwidthMbps: inst.bandwidthMbps,
    nodeGroupId: inst.nodeGroupId ?? '',
  }
}

function closeEdit() {
  editInst.value = null
}

async function reload() {
  const data = await listOperatorInstances()
  items.value = data.items
}

async function onSaveEdit() {
  if (!editInst.value || savingEdit.value) {
    return
  }
  savingEdit.value = true
  const id = editInst.value.id
  busyId.value = id
  try {
    const expireAt = `${editForm.value.expireAtLocal}:00.000000000Z`
    const patchBody: Parameters<typeof patchOperatorInstance>[1] = {
      expireAt,
      deviceLimit: editForm.value.deviceLimit,
      concurrencyLimit: editForm.value.concurrencyLimit,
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
    await reload()
  } finally {
    savingEdit.value = false
    busyId.value = ''
  }
}

async function onDisable(id: string) {
  if (busyId.value) {
    return
  }
  busyId.value = id
  try {
    await disableOperatorInstance(id)
    await reload()
  } finally {
    busyId.value = ''
  }
}

async function onEnable(id: string) {
  if (busyId.value) {
    return
  }
  busyId.value = id
  try {
    await enableOperatorInstance(id)
    await reload()
  } finally {
    busyId.value = ''
  }
}

async function onCreateForCustomer() {
  if (creating.value || !createCustomerId.value) {
    return
  }
  creating.value = true
  createError.value = false
  try {
    await createOperatorCustomerInstance(createCustomerId.value, createName.value.trim())
    createName.value = ''
    await reload()
  } catch {
    createError.value = true
  } finally {
    creating.value = false
  }
}

async function onDelete(inst: OperatorInstance) {
  if (busyId.value) {
    return
  }
  if (!window.confirm(t('operatorInstances.deleteConfirm', { name: inst.name }))) {
    return
  }
  busyId.value = inst.id
  try {
    await deleteOperatorInstance(inst.id)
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
    timezone.value = branding.timezone?.trim() || 'UTC'
  } catch {
    title.value = 'Instances'
  }
  try {
    const [groupData, customerItems] = await Promise.all([
      listOperatorNodeGroups(),
      listAllOperatorCustomers(),
    ])
    groups.value = groupData.items
    customers.value = customerItems
    await reload()
  } catch {
    items.value = []
    customers.value = []
  }
})
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.create {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: flex-end;
  margin: 1rem 0;
}
.create label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.create input,
.create select {
  min-width: 12rem;
}
.error {
  color: #b00020;
}
.list {
  border-collapse: collapse;
  margin-top: 1rem;
}
.list th,
.list td {
  border: 1px solid #ccc;
  padding: 0.5rem;
  vertical-align: top;
}
.actions button {
  margin-right: 0.25rem;
}
.edit-dialog {
  border: 1px solid #ccc;
  padding: 1rem;
  margin-top: 1rem;
  max-width: 24rem;
}
.edit-dialog label {
  display: block;
  margin-top: 0.75rem;
}
.edit-dialog input {
  display: block;
  width: 100%;
  margin-top: 0.25rem;
}
.dialog-actions {
  margin-top: 1rem;
  display: flex;
  gap: 0.5rem;
}
</style>