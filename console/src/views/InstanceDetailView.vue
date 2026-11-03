<template>
  <AppShell>
    <main id="shield-instance-detail-page" class="page">
      <p>
        <RouterLink to="/instances">{{ t('instances.backToList') }}</RouterLink>
      </p>
      <h1>{{ instance?.name ?? '…' }}</h1>
      <section class="keys">
        <h2>{{ t('instances.keysHeading') }}</h2>
        <button type="button" :disabled="creatingKey || instance?.status !== 'active'" @click="onCreateKey">
          {{ t('instances.createKey') }}
        </button>
        <p v-if="revealedKey" class="revealed-key">{{ revealedKey }}</p>
        <table v-if="keys.length" class="list">
          <thead>
            <tr>
              <th>{{ t('instances.keyPrefix') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="k in keys" :key="k.id">
              <td>{{ k.prefix }}</td>
            </tr>
          </tbody>
        </table>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  createInstanceKey,
  fetchBranding,
  getInstance,
  listInstanceKeys,
  type Instance,
  type InstanceKey,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const instance = ref<Instance | null>(null)
const keys = ref<InstanceKey[]>([])
const revealedKey = ref('')
const creatingKey = ref(false)

async function reloadKeys() {
  const id = String(route.params.id)
  const data = await listInstanceKeys(id)
  keys.value = data.items
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    document.title = branding.customerConsoleTitle
  } catch {
    document.title = 'Shield'
  }
  const id = String(route.params.id)
  try {
    instance.value = await getInstance(id)
    await reloadKeys()
  } catch {
    await router.replace('/instances')
  }
})

async function onCreateKey() {
  if (creatingKey.value || !instance.value) {
    return
  }
  creatingKey.value = true
  revealedKey.value = ''
  try {
    const out = await createInstanceKey(instance.value.id)
    revealedKey.value = out.key
    await reloadKeys()
  } finally {
    creatingKey.value = false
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
.revealed-key {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fff3cd;
  word-break: break-all;
}
</style>
