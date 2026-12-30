<template>
  <AppShell>
    <main id="shield-operator-nodes-page" class="page">
      <header class="page-header">
        <h1>{{ title }}</h1>
      </header>
      <section class="panel">
        <h2 class="panel-title">{{ t('nodes.create') }}</h2>
      <form class="create" @submit.prevent="onCreate">
        <label>
          <span>{{ t('nodes.name') }}</span>
          <input v-model="form.name" type="text" required maxlength="64" />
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
          <span>{{ t('nodes.dialAddrs') }}</span>
          <textarea v-model="form.dialAddrsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
        </label>
        <label>
          <span>{{ t('nodes.egressIps') }}</span>
          <textarea v-model="form.egressIpsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
        </label>
        <p class="hint">{{ t('nodes.ipListHint') }}</p>
        <p class="hint">{{ t('nodes.egressIpHint') }}</p>
        <p v-if="ipListError" class="error">{{ ipListError }}</p>
        <label>
          <span>{{ t('nodes.dialAddrs6') }}</span>
          <textarea v-model="form.dialAddrs6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
        </label>
        <label>
          <span>{{ t('nodes.egressIps6') }}</span>
          <textarea v-model="form.egressIps6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
        </label>
        <p class="hint">{{ t('nodes.ip6ListHint') }}</p>
        <label>
          <span>{{ t('nodes.nodeGroup') }}</span>
          <select v-model="form.nodeGroupId">
            <option value="">{{ t('nodeGroups.publicPool') }}</option>
            <option v-for="g in dedicatedGroups" :key="g.id" :value="g.id">
              {{ g.name }}
            </option>
          </select>
        </label>
        <p class="hint">
          {{ t('nodes.nodeGroupHint') }}
          <RouterLink to="/operator/node-groups">{{ t('nodes.manageNodeGroups') }}</RouterLink>
        </p>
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
      </section>
      <div v-if="nodes.length" class="table-wrap">
      <table class="list">
        <thead>
          <tr>
            <th>{{ t('nodes.name') }}</th>
            <th>{{ t('nodes.region') }}</th>
            <th>{{ t('nodes.isp') }}</th>
            <th>{{ t('nodes.nodeGroup') }}</th>
            <th>{{ t('nodes.dialAddr') }}</th>
            <th>{{ t('nodes.egressIp') }}</th>
            <th>{{ t('nodes.dialAddr6') }}</th>
            <th>{{ t('nodes.egressIp6') }}</th>
            <th>{{ t('nodes.trusted') }}</th>
            <th>{{ t('nodes.gostOk') }}</th>
            <th>{{ t('nodes.lastHeartbeat') }}</th>
            <th>{{ t('nodes.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="node in nodes" :key="node.id">
            <td>{{ node.name }}</td>
            <td>{{ node.region }}</td>
            <td>{{ node.isp || '—' }}</td>
            <td>{{ node.nodeGroupName }}</td>
            <td>{{ formatAddressList(node.dialAddrs) }}</td>
            <td>{{ formatAddressList(node.egressIps) }}</td>
            <td>{{ formatAddressList(node.dialAddrs6) }}</td>
            <td>{{ formatAddressList(node.egressIps6) }}</td>
            <td>{{ node.trusted ? t('nodes.trustedYes') : t('nodes.trustedNo') }}</td>
            <td>{{ node.gostOk ? t('nodes.gostOkYes') : t('nodes.gostOkNo') }}</td>
            <td>{{ node.lastHeartbeatAt ?? '' }}</td>
            <td class="actions">
              <button
                v-if="!node.trusted"
                type="button"
                :disabled="!node.spkiSha256 || busyId === node.id"
                @click="onTrust(node.id)"
              >
                {{ t('nodes.trust') }}
              </button>
              <button
                v-else
                type="button"
                :disabled="busyId === node.id"
                @click="onUntrust(node.id)"
              >
                {{ t('nodes.untrust') }}
              </button>
              <button type="button" :disabled="busyId === node.id" @click="openEdit(node)">
                {{ t('nodes.edit') }}
              </button>
              <button type="button" :disabled="busyId === node.id" @click="onDelete(node)">
                {{ t('nodes.delete') }}
              </button>
              <p v-if="!node.spkiSha256 && !node.lastHeartbeatAt" class="hint">
                {{ t('nodes.trustWaitHeartbeat') }}
              </p>
              <p v-else-if="!node.spkiSha256" class="hint">{{ t('nodes.trustWaitSpki') }}</p>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="nodes.length" class="hint">{{ t('nodes.manageHint') }}</p>
      </div>
      <section v-if="editingNode" class="panel edit-panel">
        <h2 class="panel-title">{{ t('nodes.editTitle', { name: editingNode.name }) }}</h2>
        <p class="hint">{{ t('nodes.hostReadonly', { host: editingNode.host }) }}</p>
        <form class="create" @submit.prevent="onSaveEdit">
          <label>
            <span>{{ t('nodes.name') }}</span>
            <input v-model="editForm.name" type="text" required maxlength="64" />
          </label>
          <label>
            <span>{{ t('nodes.region') }}</span>
            <input v-model="editForm.region" type="text" required maxlength="32" />
          </label>
          <label>
            <span>{{ t('nodes.isp') }}</span>
            <input v-model="editForm.isp" type="text" maxlength="32" />
          </label>
          <label>
            <span>{{ t('nodes.dialAddrs') }}</span>
            <textarea v-model="editForm.dialAddrsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
          </label>
          <label>
            <span>{{ t('nodes.egressIps') }}</span>
            <textarea v-model="editForm.egressIpsText" rows="3" required :placeholder="t('nodes.ipListPlaceholder')" />
          </label>
          <p v-if="editIpListError" class="error">{{ editIpListError }}</p>
          <label>
            <span>{{ t('nodes.dialAddrs6') }}</span>
            <textarea v-model="editForm.dialAddrs6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
          </label>
          <label>
            <span>{{ t('nodes.egressIps6') }}</span>
            <textarea v-model="editForm.egressIps6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
          </label>
          <button type="submit" :disabled="savingEdit">{{ t('nodes.saveEdit') }}</button>
          <button type="button" :disabled="savingEdit" @click="closeEdit">
            {{ t('nodes.cancelEdit') }}
          </button>
        </form>
        <p class="hint">{{ t('nodes.editEffectHint') }}</p>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import {
  createOperatorNode,
  fetchBranding,
  listOperatorNodeGroups,
  deleteOperatorNode,
  listOperatorNodes,
  patchOperatorNode,
  trustOperatorNode,
  untrustOperatorNode,
  type OperatorNodeGroup,
  type CreateOperatorNodeBody,
  type PatchOperatorNodeBody,
  type OperatorNode,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { controlInstallUrl } from '../controlInstallUrl'
import { buildNodeInstallCommand } from '../buildNodeInstallCommand'
import { formatAddressList } from '../utils/formatAddressList'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const creating = ref(false)
const installCommand = ref('')
const copied = ref(false)
const nodes = ref<OperatorNode[]>([])
const busyId = ref('')
const editingNode = ref<OperatorNode | null>(null)
const savingEdit = ref(false)
const groups = ref<OperatorNodeGroup[]>([])
const dedicatedGroups = computed(() => groups.value.filter((g) => !g.shared))

const form = reactive({
  name: '',
  dialAddrsText: '',
  egressIpsText: '',
  region: '',
  isp: '',
  dialAddrs6Text: '',
  egressIps6Text: '',
  nodeGroupId: '',
})

const ipListError = ref('')
const editIpListError = ref('')

const editForm = reactive({
  name: '',
  dialAddrsText: '',
  egressIpsText: '',
  region: '',
  isp: '',
  dialAddrs6Text: '',
  egressIps6Text: '',
})

function joinAddressList(addrs: string[] | null | undefined): string {
  if (!addrs || addrs.length === 0) {
    return ''
  }
  return addrs.join('\n')
}

function parseIpList(raw: string): string[] {
  return raw
    .split(/[\n,]+/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

type NodeAddressForm = {
  name: string
  region: string
  isp: string
  dialAddrsText: string
  egressIpsText: string
  dialAddrs6Text: string
  egressIps6Text: string
  nodeGroupId?: string
}

function buildNodeAddressBody(
  src: NodeAddressForm,
  setError: (msg: string) => void,
): PatchOperatorNodeBody | null {
  setError('')
  const dialAddrs = parseIpList(src.dialAddrsText)
  const egressIps = parseIpList(src.egressIpsText)
  if (dialAddrs.length === 0 || egressIps.length === 0) {
    setError(t('nodes.ipListRequired'))
    return null
  }
  if (dialAddrs.length !== egressIps.length) {
    setError(t('nodes.ipListMismatch'))
    return null
  }
  const dialAddrs6 = parseIpList(src.dialAddrs6Text)
  const egressIps6 = parseIpList(src.egressIps6Text)
  const hasV6 = dialAddrs6.length > 0 || egressIps6.length > 0
  if (hasV6 && (dialAddrs6.length === 0 || egressIps6.length === 0)) {
    setError(t('nodes.ip6ListRequired'))
    return null
  }
  if (dialAddrs6.length !== egressIps6.length) {
    setError(t('nodes.ip6ListMismatch'))
    return null
  }
  const body: PatchOperatorNodeBody = {
    name: src.name.trim(),
    dialAddrs,
    egressIps,
    region: src.region.trim(),
    isp: src.isp.trim(),
  }
  if (dialAddrs6.length > 0) {
    body.dialAddrs6 = dialAddrs6
    body.egressIps6 = egressIps6
  }
  return body
}

function buildCreateBody(): CreateOperatorNodeBody | null {
  const base = buildNodeAddressBody(form, (msg) => {
    ipListError.value = msg
  })
  if (!base) {
    return null
  }
  const body: CreateOperatorNodeBody = { ...base }
  if (form.nodeGroupId) {
    body.nodeGroupId = form.nodeGroupId
  }
  return body
}

async function reloadGroups() {
  const data = await listOperatorNodeGroups()
  groups.value = data.items ?? []
}

async function reloadNodes() {
  const data = await listOperatorNodes()
  nodes.value = data.items ?? []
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
    installCommand.value = buildNodeInstallCommand(
      out,
      controlInstallUrl({
        hostname: window.location.hostname,
        port: window.location.port,
        protocol: window.location.protocol,
      }),
    )
    await reloadNodes()
  } finally {
    creating.value = false
  }
}

async function copyInstall() {
  if (!installCommand.value) {
    return
  }
  await navigator.clipboard.writeText(installCommand.value)
  copied.value = true
}

async function onTrust(nodeID: string) {
  if (busyId.value) {
    return
  }
  busyId.value = nodeID
  try {
    await trustOperatorNode(nodeID)
    await reloadNodes()
  } finally {
    busyId.value = ''
  }
}

async function onUntrust(nodeID: string) {
  if (busyId.value) {
    return
  }
  busyId.value = nodeID
  try {
    await untrustOperatorNode(nodeID)
    await reloadNodes()
  } finally {
    busyId.value = ''
  }
}

function openEdit(node: OperatorNode) {
  editingNode.value = node
  editIpListError.value = ''
  editForm.name = node.name
  editForm.region = node.region
  editForm.isp = node.isp ?? ''
  editForm.dialAddrsText = joinAddressList(node.dialAddrs)
  editForm.egressIpsText = joinAddressList(node.egressIps)
  editForm.dialAddrs6Text = joinAddressList(node.dialAddrs6)
  editForm.egressIps6Text = joinAddressList(node.egressIps6)
}

function closeEdit() {
  editingNode.value = null
  editIpListError.value = ''
}

async function onSaveEdit() {
  if (!editingNode.value || savingEdit.value) {
    return
  }
  const body = buildNodeAddressBody(editForm, (msg) => {
    editIpListError.value = msg
  })
  if (!body) {
    return
  }
  const nodeID = editingNode.value.id
  savingEdit.value = true
  try {
    await patchOperatorNode(nodeID, body)
    await reloadNodes()
    closeEdit()
  } finally {
    savingEdit.value = false
  }
}

async function onDelete(node: OperatorNode) {
  if (busyId.value) {
    return
  }
  if (!window.confirm(t('nodes.deleteConfirm', { name: node.name }))) {
    return
  }
  busyId.value = node.id
  try {
    await deleteOperatorNode(node.id)
    await reloadNodes()
  } finally {
    busyId.value = ''
  }
}
</script>

