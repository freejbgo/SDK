<template>
  <AppShell>
    <main id="shield-operator-instances-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('operatorInstances.backToNodes') }}</RouterLink>
        ·
        <RouterLink to="/operator/customers">{{ t('customers.nav') }}</RouterLink>
      </p>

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
            <th>{{ t('operatorInstances.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="inst in items" :key="inst.id">
            <td>{{ inst.customerEmail }}</td>
            <td>{{ inst.name }}</td>
            <td>{{ statusLabel(inst.status) }}</td>
            <td>{{ formatInstant(inst.expireAt, timezone, locale) }}</td>
            <td>{{ inst.deviceLimit }}</td>
            <td>{{ inst.concurrencyLimit }}</td>
            <td>{{ inst.bandwidthMbps }}</td>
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
  disableOperatorInstance,
  enableOperatorInstance,
  fetchBranding,
  listOperatorInstances,
  patchOperatorInstance,
  type OperatorInstance,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { formatInstant } from '../utils/formatTime'

const { t, locale } = useI18n()
const router = useRouter()

const title = ref('')
const timezone = ref('UTC')
const items = ref<OperatorInstance[]>([])
const busyId = ref('')
const editInst = ref<OperatorInstance | null>(null)
const savingEdit = ref(false)
const editForm = ref({
  expireAtLocal: '',
  deviceLimit: 1,
  concurrencyLimit: 1,
  bandwidthMbps: 1,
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
    await patchOperatorInstance(id, {
      expireAt,
      deviceLimit: editForm.value.deviceLimit,
      concurrencyLimit: editForm.value.concurrencyLimit,
      bandwidthMbps: editForm.value.bandwidthMbps,
    })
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
    await reload()
  } catch {
    items.value = []
  }
})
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