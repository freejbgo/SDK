<template>
  <AppShell>
    <main id="shield-operator-nodes-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/instances">{{ t('operatorInstances.viewInstances') }}</RouterLink>
        ·
        <RouterLink to="/operator/settings">{{ t('settings.nav') }}</RouterLink>
      </p>
      <form class="create" @submit.prevent="onCreate">
        <label>
          <span>{{ t('nodes.name') }}</span>
          <input v-model="form.name" type="text" required maxlength="64" />
        </label>
        <label>
          <span>{{ t('nodes.host') }}</span>
          <input v-model="form.host" type="text" required />
        </label>
        <label>
          <span>{{ t('nodes.dialAddr') }}</span>
          <input v-model="form.dialAddr" type="text" required />
        </label>
        <label>
          <span>{{ t('nodes.egressIp') }}</span>
          <input v-model="form.egressIp" type="text" required />
        </label>
        <label>
          <span>{{ t('nodes.region') }}</span>
          <input v-model="form.region" type="text" required maxlength="32" />
        </label>
        <label>
          <span>{{ t('nodes.isp') }}</span>
          <input v-model="form.isp" type="text" maxlength="32" />
        </label>
        <label>
          <span>{{ t('nodes.dialAddr6') }}</span>
          <input v-model="form.dialAddr6" type="text" />
        </label>
        <label>
          <span>{{ t('nodes.egressIp6') }}</span>
          <input v-model="form.egressIp6" type="text" />
        </label>
        <button type="submit" :disabled="creating">{{ t('nodes.create') }}</button>
      </form>
      <div v-if="revealedSecret || revealedServerKeyPem" class="revealed">
        <p v-if="revealedSecret">
          <strong>{{ t('nodes.secretLabel') }}</strong>
        </p>
        <pre v-if="revealedSecret" class="pem">{{ revealedSecret }}</pre>
        <p v-if="revealedServerKeyPem">
          <strong>{{ t('nodes.serverKeyPemLabel') }}</strong>
        </p>
        <pre v-if="revealedServerKeyPem" class="pem">{{ revealedServerKeyPem }}</pre>
      </div>
      <table v-if="nodes.length" class="list">
        <thead>
          <tr>
            <th>{{ t('nodes.name') }}</th>
            <th>{{ t('nodes.dialAddr') }}</th>
            <th>{{ t('nodes.egressIp') }}</th>
            <th>{{ t('nodes.dialAddr6') }}</th>
            <th>{{ t('nodes.egressIp6') }}</th>
            <th>{{ t('nodes.trusted') }}</th>
            <th>{{ t('nodes.lastHeartbeat') }}</th>
            <th>{{ t('nodes.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="node in nodes" :key="node.id">
            <td>{{ node.name }}</td>
            <td>{{ node.dialAddr }}</td>
            <td>{{ node.egressIp }}</td>
            <td>{{ node.dialAddr6 ?? '' }}</td>
            <td>{{ node.egressIp6 ?? '' }}</td>
            <td>{{ node.trusted ? t('nodes.trustedYes') : t('nodes.trustedNo') }}</td>
            <td>{{ node.lastHeartbeatAt ?? '' }}</td>
            <td>
              <button
                type="button"
                :disabled="!node.spkiSha256 || node.trusted || trustingId === node.id"
                @click="onTrust(node.id)"
              >
                {{ t('nodes.trust') }}
              </button>
              <span v-if="!node.spkiSha256" class="hint">{{ t('nodes.trustWaitHeartbeat') }}</span>
            </td>
          </tr>
        </tbody>
      </table>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  createOperatorNode,
  fetchBranding,
  listOperatorNodes,
  trustOperatorNode,
  type CreateOperatorNodeBody,
  type OperatorNode,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const creating = ref(false)
const revealedSecret = ref('')
const revealedServerKeyPem = ref('')
const nodes = ref<OperatorNode[]>([])
const trustingId = ref('')

const form = reactive({
  name: '',
  host: '',
  dialAddr: '',
  egressIp: '',
  region: '',
  isp: '',
  dialAddr6: '',
  egressIp6: '',
})

function buildCreateBody(): CreateOperatorNodeBody | null {
  const d6 = form.dialAddr6.trim()
  const e6 = form.egressIp6.trim()
  const hasD6 = d6 !== ''
  const hasE6 = e6 !== ''
  if (hasD6 !== hasE6) {
    return null
  }
  const body: CreateOperatorNodeBody = {
    name: form.name.trim(),
    host: form.host.trim(),
    dialAddr: form.dialAddr.trim(),
    egressIp: form.egressIp.trim(),
    region: form.region.trim(),
    isp: form.isp.trim(),
  }
  if (hasD6 && hasE6) {
    body.dialAddr6 = d6
    body.egressIp6 = e6
  }
  return body
}

async function reloadNodes() {
  const data = await listOperatorNodes()
  nodes.value = data.items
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
  } catch {
    title.value = 'Nodes'
  }
  try {
    await reloadNodes()
  } catch {
    nodes.value = []
  }
})

async function onCreate() {
  if (creating.value) {
    return
  }
  const body = buildCreateBody()
  if (!body) {
    return
  }
  creating.value = true
  revealedSecret.value = ''
  revealedServerKeyPem.value = ''
  try {
    const out = await createOperatorNode(body)
    revealedSecret.value = out.secret
    revealedServerKeyPem.value = out.serverKeyPem
    await reloadNodes()
  } finally {
    creating.value = false
  }
}

async function onTrust(nodeID: string) {
  if (trustingId.value) {
    return
  }
  trustingId.value = nodeID
  try {
    await trustOperatorNode(nodeID)
    await reloadNodes()
  } finally {
    trustingId.value = ''
  }
}
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.create {
  display: grid;
  gap: 0.75rem;
  max-width: 28rem;
  margin-bottom: 1.5rem;
}
.create label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.revealed {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fff3cd;
}
.pem {
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0.5rem 0 1rem;
  font-size: 0.85rem;
}
.list {
  border-collapse: collapse;
  margin-top: 2rem;
}
.list th,
.list td {
  border: 1px solid #ccc;
  padding: 0.5rem;
}
.hint {
  display: block;
  font-size: 0.85rem;
  color: #666;
  margin-top: 0.25rem;
}
</style>
