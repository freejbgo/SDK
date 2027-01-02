<template>
  <AppShell>
    <main id="shield-operator-node-groups-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <p class="hint">{{ t('nodeGroups.intro') }}</p>
      <p class="hint">
        <RouterLink to="/operator/nodes">{{ t('nodeGroups.backToNodes') }}</RouterLink>
      </p>

      <section class="panel">
        <h2 class="panel-title">{{ t('nodeGroups.listTitle') }}</h2>
        <table v-if="groups.length" class="list">
          <thead>
            <tr>
              <th>{{ t('nodeGroups.columnName') }}</th>
              <th>{{ t('nodeGroups.columnKind') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="g in groups" :key="g.id">
              <td>{{ g.name }}</td>
              <td>{{ g.shared ? t('nodeGroups.kindPublic') : t('nodeGroups.kindDedicated') }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else-if="!loading" class="hint">{{ t('nodeGroups.empty') }}</p>
      </section>

      <section class="panel">
        <h2 class="panel-title">{{ t('nodeGroups.createSectionTitle') }}</h2>
        <p class="hint">{{ t('nodeGroups.createHint') }}</p>
        <form class="create-inline" @submit.prevent="onCreateGroup">
          <label>
            <span>{{ t('nodeGroups.newName') }}</span>
            <input v-model="newGroupName" type="text" maxlength="64" required />
          </label>
          <button type="submit" :disabled="creating">{{ t('nodeGroups.create') }}</button>
        </form>
        <p v-if="listLoadError" class="error">{{ listLoadError }}</p>
        <p v-if="createErrorMessage" class="error">{{ createErrorMessage }}</p>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  createOperatorNodeGroup,
  fetchBranding,
  listOperatorNodeGroups,
  type OperatorNodeGroup,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const groups = ref<OperatorNodeGroup[]>([])
const loading = ref(true)
const creating = ref(false)
const createErrorCode = ref('')
const listLoadError = ref('')
const newGroupName = ref('')

const createErrorMessage = computed(() => {
  if (!createErrorCode.value) {
    return ''
  }
  if (createErrorCode.value === 'name_taken') {
    return t('nodeGroups.nameTaken')
  }
  return t('nodeGroups.createFailed')
})

async function reload() {
  try {
    const data = await listOperatorNodeGroups()
    groups.value = data.items ?? []
    listLoadError.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return
    }
    listLoadError.value = t('nodeGroups.loadFailed')
  }
}

async function onCreateGroup() {
  if (creating.value) {
    return
  }
  const name = newGroupName.value.trim()
  if (!name) {
    return
  }
  creating.value = true
  createErrorCode.value = ''
  try {
    await createOperatorNodeGroup(name)
    newGroupName.value = ''
    await reload()
    listLoadError.value = ''
  } catch (e) {
    createErrorCode.value = e instanceof Error ? e.message : 'create_node_group_failed'
  } finally {
    creating.value = false
  }
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    title.value = t('nodeGroups.pageTitle', {
      product: branding.operatorConsoleTitle ?? branding.productName,
    })
    document.title = t('nodeGroups.pageTitle', {
      product: branding.operatorConsoleTitle ?? branding.productName,
    })
  } catch {
    title.value = t('nodeGroups.pageTitleStandalone')
    document.title = title.value
  }
  try {
    await reload()
    listLoadError.value = ''
  } catch {
    listLoadError.value = t('nodeGroups.loadFailed')
  } finally {
    loading.value = false
  }
})
</script>