<template>
  <AppShell>
    <main id="shield-instances-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/sdk">{{ t('nav.sdkDownload') }}</RouterLink>
      </p>
      <form class="create" @submit.prevent="onCreate">
        <label>
          <span>{{ t('instances.name') }}</span>
          <input v-model="newName" type="text" required maxlength="64" />
        </label>
        <button type="submit" :disabled="creating">{{ t('instances.create') }}</button>
      </form>
      <p v-if="enableError" class="error">{{ t('instances.enableExpired') }}</p>
      <table v-if="items.length" class="list">
        <thead>
          <tr>
            <th>{{ t('instances.name') }}</th>
            <th>{{ t('instances.status') }}</th>
            <th>{{ t('instances.expireAt') }}</th>
            <th>{{ t('instances.deviceLimit') }}</th>
            <th>{{ t('instances.concurrencyLimit') }}</th>
            <th>{{ t('instances.bandwidthMbps') }}</th>
            <th>{{ t('instances.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in items" :key="row.id">
            <td>
              <RouterLink :to="`/instances/${row.id}`">{{ row.name }}</RouterLink>
            </td>
            <td>{{ statusLabel(row.status) }}</td>
            <td>{{ row.expireAt }}</td>
            <td>{{ row.deviceLimit }}</td>
            <td>{{ row.concurrencyLimit }}</td>
            <td>{{ row.bandwidthMbps }}</td>
            <td class="actions">
              <button
                v-if="row.status === 'active'"
                type="button"
                :disabled="busyId === row.id"
                @click="onDisable(row.id)"
              >
                {{ t('instances.disable') }}
              </button>
              <button
                v-if="row.status === 'disabled'"
                type="button"
                :disabled="busyId === row.id"
                @click="onEnable(row.id)"
              >
                {{ t('instances.enable') }}
              </button>
              <button
                type="button"
                :disabled="busyId === row.id"
                @click="onDelete(row.id)"
              >
                {{ t('instances.delete') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <button v-if="nextCursor" type="button" class="more" @click="loadMore">
        {{ t('instances.loadMore') }}
      </button>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  createInstance,
  deleteInstance,
  disableInstance,
  enableInstance,
  fetchBranding,
  listInstances,
  type Instance,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const items = ref<Instance[]>([])
const nextCursor = ref('')
const newName = ref('')
const creating = ref(false)
const busyId = ref('')
const enableError = ref(false)

function statusLabel(status: string) {
  const key = `instances.statusValues.${status}` as const
  const translated = t(key)
  return translated === key ? status : translated
}

async function loadList(reset: boolean) {
  const data = await listInstances(reset ? undefined : nextCursor.value || undefined)
  if (reset) {
    items.value = data.items
  } else {
    items.value = [...items.value, ...data.items]
  }
  nextCursor.value = data.nextCursor
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    title.value = branding.customerConsoleTitle ?? branding.productName
    document.title = branding.customerConsoleTitle
  } catch {
    title.value = 'Instances'
  }
  try {
    nextCursor.value = ''
    await loadList(true)
  } catch {
    items.value = []
  }
})

async function onCreate() {
  if (creating.value || !newName.value.trim()) {
    return
  }
  creating.value = true
  try {
    await createInstance(newName.value.trim())
    newName.value = ''
    nextCursor.value = ''
    await loadList(true)
  } finally {
    creating.value = false
  }
}

async function onDisable(id: string) {
  busyId.value = id
  try {
    await disableInstance(id)
    nextCursor.value = ''
    await loadList(true)
  } finally {
    busyId.value = ''
  }
}

async function onEnable(id: string) {
  enableError.value = false
  busyId.value = id
  try {
    await enableInstance(id)
    nextCursor.value = ''
    await loadList(true)
  } catch (err) {
    if (err instanceof Error && err.message === 'instance_expired') {
      enableError.value = true
    }
  } finally {
    busyId.value = ''
  }
}

async function onDelete(id: string) {
  busyId.value = id
  try {
    await deleteInstance(id)
    nextCursor.value = ''
    await loadList(true)
  } finally {
    busyId.value = ''
  }
}

async function loadMore() {
  if (!nextCursor.value) {
    return
  }
  await loadList(false)
}
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.create {
  margin-bottom: 1.5rem;
  max-width: 24rem;
}
.create label {
  display: block;
  margin-bottom: 0.5rem;
}
.create input {
  width: 100%;
  padding: 0.5rem;
  box-sizing: border-box;
}
.list {
  border-collapse: collapse;
  width: 100%;
}
.list th,
.list td {
  border: 1px solid #ccc;
  padding: 0.5rem;
  text-align: left;
}
.actions button {
  margin-right: 0.25rem;
}
.more {
  margin-top: 1rem;
}
.error {
  color: #b00020;
}
</style>
