<template>
  <AppShell>
    <main id="shield-operator-instances-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/nodes">{{ t('operatorInstances.backToNodes') }}</RouterLink>
      </p>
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
import { fetchBranding, listOperatorInstances, type OperatorInstance } from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const items = ref<OperatorInstance[]>([])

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
    title.value = 'Instances'
  }
  try {
    const data = await listOperatorInstances()
    items.value = data.items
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
</style>
