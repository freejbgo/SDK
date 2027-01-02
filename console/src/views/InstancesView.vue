<template>
  <AppShell>
    <main id="shield-instances-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <section class="panel">
      <p v-if="instanceQuota" class="hint">
        {{ t('instances.quotaSummary', { count: instanceQuota.count, limit: instanceQuota.limit }) }}
        {{ t('instances.quotaSummaryHint') }}
      </p>
      <p v-if="createError" class="error">{{ createError }}</p>
      <form class="create" @submit.prevent="onCreate">
        <label>
          <span>{{ t('instances.name') }}</span>
          <input v-model="newName" type="text" required maxlength="64" />
        </label>
        <button type="submit" :disabled="creating">{{ t('instances.create') }}</button>
      </form>
      </section>
      <p v-if="enableError" class="error">{{ enableError }}</p>
      <p v-if="actionError" class="error">{{ actionError }}</p>
      <p v-if="listLoadError" class="error">{{ listLoadError }}</p>
      <div v-if="items.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('instances.name') }}</th>
            <th>{{ t('instances.status') }}</th>
            <th>{{ t('instances.expireAt') }}</th>
            <th>{{ t('instances.deviceLimit') }}</th>
            <th>{{ t('instances.bandwidthMbps') }}</th>
            <th>{{ t('instances.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in items" :key="row.id">
            <td>
              <RouterLink :to="`/instances/${row.id}`">{{ row.name }}</RouterLink>
            </td>
            <td>{{ statusLabel(instanceUIStatus(row)) }}</td>
            <td :title="row.expireAt">{{ formatAt(row.expireAt) }}</td>
            <td>{{ row.deviceLimit }}</td>
            <td>{{ row.bandwidthMbps }}</td>
            <td class="actions">
              <button
                v-if="instanceShowsDisable(row)"
                type="button"
                :disabled="busyId === row.id"
                @click="onDisable(row.id)"
              >
                {{ t('instances.disable') }}
              </button>
              <button
                v-if="instanceShowsEnable(row)"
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
      </div>
      <button v-if="nextCursor" type="button" class="more" :disabled="loadingMore" @click="loadMore">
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
import { useBrandingTimeFormat } from '../composables/useBrandingTimeFormat'

const { t } = useI18n()
const { formatAt, setTimezone } = useBrandingTimeFormat()
const router = useRouter()

const title = ref('')
const items = ref<Instance[]>([])
const nextCursor = ref('')
const newName = ref('')
const creating = ref(false)
const createError = ref('')
const busyId = ref('')
const enableError = ref('')
const actionError = ref('')
const listLoadError = ref('')
const loadingMore = ref(false)
const instanceQuota = ref<{ count: number; limit: number } | null>(null)

function instanceUIStatus(row: Instance) {
  return row.displayStatus ?? row.status
}

/** Align action buttons with displayStatus (past-due active shows Expired + Enable, not Disable only). */
function instanceShowsDisable(row: Instance): boolean {
  if (row.status !== 'active') {
    return false
  }
  return instanceUIStatus(row) === 'active'
}

function instanceShowsEnable(row: Instance): boolean {
  if (row.status === 'disabled' || row.status === 'expired') {
    return true
  }
  if (row.status === 'active') {
    return instanceUIStatus(row) === 'expired'
  }
  return false
}

function statusLabel(status: string) {
  const key = `instances.statusValues.${status}` as const
  const translated = t(key)
  return translated === key ? status : translated
}

async function loadList(reset: boolean) {
  const data = await listInstances(reset ? undefined : nextCursor.value || undefined)
  if (reset) {
    items.value = data.items
    instanceQuota.value = data.instanceQuota ?? null
  } else {
    items.value = [...items.value, ...data.items]
  }
  nextCursor.value = data.nextCursor
  listLoadError.value = ''
}

/** Refreshes list; returns false on load failure without conflating with mutation errors. */
async function refreshList(reset: boolean): Promise<boolean> {
  try {
    await loadList(reset)
    return true
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return false
    }
    if (reset) {
      listLoadError.value = t('instances.loadFailed')
    } else {
      actionError.value = t('instances.loadMoreFailed')
    }
    return false
  }
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    title.value = branding.customerConsoleTitle ?? branding.productName
    document.title = branding.customerConsoleTitle ?? branding.productName
    setTimezone(branding.timezone)
  } catch {
    title.value = t('nav.myInstances')
  }
  nextCursor.value = ''
  if (!(await refreshList(true))) {
    items.value = []
  }
})

async function onCreate() {
  if (creating.value || !newName.value.trim()) {
    return
  }
  creating.value = true
  createError.value = ''
  try {
    await createInstance(newName.value.trim())
    newName.value = ''
    nextCursor.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'instance_cap_reached') {
      createError.value = t('instances.capReached')
    } else if (e instanceof Error && e.message === 'name_taken') {
      createError.value = t('instances.nameTaken')
    } else {
      createError.value = t('instances.createFailed')
    }
    creating.value = false
    return
  }
  creating.value = false
  await refreshList(true)
}

async function onDisable(id: string) {
  actionError.value = ''
  busyId.value = id
  try {
    await disableInstance(id)
  } catch (e) {
    if (e instanceof Error && e.message === 'instance_inactive') {
      actionError.value = t('instances.disableInactive')
    } else {
      actionError.value = t('instances.actionFailed')
    }
    return
  } finally {
    busyId.value = ''
  }
  nextCursor.value = ''
  await refreshList(true)
}

async function onEnable(id: string) {
  enableError.value = ''
  busyId.value = id
  try {
    await enableInstance(id)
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
  nextCursor.value = ''
  await refreshList(true)
}

async function onDelete(id: string) {
  actionError.value = ''
  busyId.value = id
  try {
    await deleteInstance(id)
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    if (code === 'not_found') {
      actionError.value = t('instances.deleteNotFound')
    } else {
      actionError.value = t('instances.actionFailed')
    }
    return
  } finally {
    busyId.value = ''
  }
  nextCursor.value = ''
  await refreshList(true)
}

async function loadMore() {
  if (loadingMore.value || !nextCursor.value) {
    return
  }
  loadingMore.value = true
  actionError.value = ''
  try {
    await refreshList(false)
  } finally {
    loadingMore.value = false
  }
}
</script>

