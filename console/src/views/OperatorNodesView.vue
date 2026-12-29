<template>
  <AppShell>
    <main id="shield-operator-nodes-page" class="page">
      <h1>{{ title }}</h1>
      <p>
        <RouterLink to="/operator/customers">{{ t('customers.nav') }}</RouterLink>
        ·
        <RouterLink to="/operator/instances">{{ t('operatorInstances.viewInstances') }}</RouterLink>
        ·
        <RouterLink to="/operator/settings">{{ t('settings.nav') }}</RouterLink>
        ·
        <RouterLink to="/operator/usage">{{ t('usage.nav') }}</RouterLink>
        ·
        <RouterLink to="/operator/audit">{{ t('audit.nav') }}</RouterLink>
        ·
        <RouterLink to="/operator/alerts">{{ t('alerts.nav') }}</RouterLink>
      </p>
      <form class="create-inline" @submit.prevent="onCreateGroup">
        <label>
          <span>{{ t('nodeGroups.newName') }}</span>
          <input v-model="newGroupName" type="text" maxlength="64" required />
        </label>
        <button type="submit" :disabled="creatingGroup">{{ t('nodeGroups.create') }}</button>
      </form>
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
          <span>{{ t('nodes.dialAddrs') }}</span>
          <textarea v-model="form.dialAddrsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
        </label>
        <label>
          <span>{{ t('nodes.egressIps') }}</span>
          <textarea v-model="form.egressIpsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
        </label>
        <p class="hint">{{ t('nodes.ipListHint') }}</p>
        <p v-if="ipListError" class="error">{{ ipListError }}</p>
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
        <label>
          <span>{{ t('nodes.nodeGroup') }}</span>
          <select v-model="form.nodeGroupId">
            <option value="">{{ t('nodeGroups.publicPool') }}</option>
            <option v-for="g in dedicatedGroups" :key="g.id" :value="g.id">
              {{ g.name }}
            </option>
          </select>
        </label>
        <button type="submit" :disabled="creating">{{ t('nodes.create') }}</button>
      </form>
      <div v-if="installCommand" class="revealed">
        <p>
          <strong>{{ t('nodes.installCommandLabel') }}</strong>
        </p>
        <p class="hint">{{ t('nodes.installCommandHint') }}</p>
        <pre class="pem">{{ installCommand }}</pre>
        <button type="button" @click="copyInstall">{{ t('nodes.copyInstall') }}</button>
        <p v-if="copied" class="hint">{{ t('nodes.copied') }}</p>
      </div>
      <table v-if="nodes.length" class="list">
        <thead>
          <tr>
            <th>{{ t('nodes.name') }}</th>
            <th>{{ t('nodes.nodeGroup') }}</th>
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
            <td>{{ node.nodeGroupName }}</td>
            <td>{{ node.dialAddrs.join(', ') }}</td>
            <td>{{ node.egressIps.join(', ') }}</td>
            <td>{{ node.dialAddrs6.join(', ') }}</td>
            <td>{{ node.egressIps6.join(', ') }}</td>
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
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  createOperatorNode,
  createOperatorNodeGroup,
  fetchBranding,
  listOperatorNodeGroups,
  listOperatorNodes,
  trustOperatorNode,
  type OperatorNodeGroup,
  type CreateOperatorNodeBody,
  type OperatorNode,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { controlInstallUrl } from '../controlInstallUrl'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const creating = ref(false)
const installCommand = ref('')
const copied = ref(false)
const nodes = ref<OperatorNode[]>([])
const trustingId = ref('')
const creatingGroup = ref(false)
const newGroupName = ref('')
const groups = ref<OperatorNodeGroup[]>([])
const dedicatedGroups = computed(() => groups.value.filter((g) => !g.shared))

const form = reactive({
  name: '',
  host: '',
  dialAddrsText: '',
  egressIpsText: '',
  region: '',
  isp: '',
  dialAddr6: '',
  egressIp6: '',
  nodeGroupId: '',
})

const ipListError = ref('')

function parseIpList(raw: string): string[] {
  return raw
    .split(/[\n,]+/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

function buildCreateBody(): CreateOperatorNodeBody | null {
  ipListError.value = ''
  const dialAddrs = parseIpList(form.dialAddrsText)
  const egressIps = parseIpList(form.egressIpsText)
  if (dialAddrs.length === 0 || egressIps.length === 0) {
    ipListError.value = t('nodes.ipListRequired')
    return null
  }
  if (dialAddrs.length !== egressIps.length) {
    ipListError.value = t('nodes.ipListMismatch')
    return null
  }
  const d6 = form.dialAddr6.trim()
  const e6 = form.egressIp6.trim()
  const hasD6 = d6 !== ''
  const hasE6 = e6 !== ''
  if (hasD6 !== hasE6) {
    ipListError.value = t('nodes.ipv6PairRequired')
    return null
  }
  const body: CreateOperatorNodeBody = {
    name: form.name.trim(),
    host: form.host.trim(),
    dialAddrs,
    egressIps,
    region: form.region.trim(),
    isp: form.isp.trim(),
  }
  if (hasD6 && hasE6) {
    body.dialAddrs6 = [d6]
    body.egressIps6 = [e6]
  }
  if (form.nodeGroupId) {
    body.nodeGroupId = form.nodeGroupId
  }
  return body
}

async function reloadGroups() {
  const data = await listOperatorNodeGroups()
  groups.value = data.items
}

async function onCreateGroup() {
  if (creatingGroup.value) {
    return
  }
  const name = newGroupName.value.trim()
  if (!name) {
    return
  }
  creatingGroup.value = true
  try {
    await createOperatorNodeGroup(name)
    newGroupName.value = ''
    await reloadGroups()
  } finally {
    creatingGroup.value = false
  }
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
    await reloadGroups()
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
  installCommand.value = ''
  copied.value = false
  try {
    const out = await createOperatorNode(body)
    installCommand.value = buildInstallCommand(out)
    await reloadNodes()
  } finally {
    creating.value = false
  }
}

function shellSingleQuote(value: string): string {
  return `'${value.replace(/'/g, `'\\''`)}'`
}

function buildInstallCommand(out: { id: string; secret: string; serverCertPem: string; serverKeyPem: string }): string {
  const cert = btoa(out.serverCertPem)
  const key = btoa(out.serverKeyPem)
  const run = [
    './node.sh',
    '--control-url',
    shellSingleQuote(
      controlInstallUrl({
        hostname: window.location.hostname,
        port: window.location.port,
        protocol: window.location.protocol,
      }),
    ),
    '--node-id',
    shellSingleQuote(out.id),
    '--secret',
    shellSingleQuote(out.secret),
    '--server-cert-b64',
    shellSingleQuote(cert),
    '--server-key-b64',
    shellSingleQuote(key),
  ].join(' ')
  return `curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ${run}`
}

async function copyInstall() {
  if (!installCommand.value) {
    return
  }
  await navigator.clipboard.writeText(installCommand.value)
  copied.value = true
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
.create-inline {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: flex-end;
  margin-bottom: 1rem;
}
.create-inline label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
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
.error {
  color: #b00;
  font-size: 0.9rem;
}
</style>
