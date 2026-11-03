<template>
  <AppShell>
    <main id="shield-instances-page" class="page">
      <h1>{{ title }}</h1>
      <form class="create" @submit.prevent="onCreate">
        <label>
          <span>{{ t('instances.name') }}</span>
          <input v-model="newName" type="text" required maxlength="64" />
        </label>
        <button type="submit" :disabled="creating">{{ t('instances.create') }}</button>
      </form>
      <table v-if="items.length" class="list">
        <thead>
          <tr>
            <th>{{ t('instances.name') }}</th>
            <th>{{ t('instances.status') }}</th>
            <th>{{ t('instances.expireAt') }}</th>
            <th>{{ t('instances.deviceLimit') }}</th>
            <th>{{ t('instances.concurrencyLimit') }}</th>
            <th>{{ t('instances.bandwidthMbps') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in items" :key="row.id">
            <td>{{ row.name }}</td>
            <td>{{ row.status }}</td>
            <td>{{ row.expireAt }}</td>
            <td>{{ row.deviceLimit }}</td>
            <td>{{ row.concurrencyLimit }}</td>
            <td>{{ row.bandwidthMbps }}</td>
          </tr>
        </tbody>
      </table>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { createInstance, fetchBranding, listInstances, type Instance } from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const items = ref<Instance[]>([])
const newName = ref('')
const creating = ref(false)

async function loadList() {
  const data = await listInstances()
  items.value = data.items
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
    await loadList()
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
    await loadList()
  } finally {
    creating.value = false
  }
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
</style>
