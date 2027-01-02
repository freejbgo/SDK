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
        <p v-if="createApiError" class="error">{{ createApiError }}</p>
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
        <p v-if="copyFailed" class="error">{{ t('common.copyFailed') }}</p>
      </div>
      </section>
      <p v-if="listLoadError" class="error">{{ listLoadError }}</p>
      <p v-if="actionApiError" class="error">{{ actionApiError }}</p>
      <div v-if="nodes.length" class="table-wrap">
      <table class="list nodes-table">
        <thead>
          <tr>
            <th>{{ t('nodes.name') }}</th>
            <th>{{ t('nodes.host') }}</th>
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
            <td class="cell-name">{{ node.name }}</td>
            <td class="cell-host" :title="node.host">{{ node.host }}</td>
            <td class="cell-compact">{{ node.region }}</td>
            <td class="cell-compact">{{ node.isp || '—' }}</td>
            <td class="cell-compact">{{ node.nodeGroupName }}</td>
            <td class="cell-addr" :title="formatAddressList(node.dialAddrs)">
              {{ formatAddressList(node.dialAddrs) }}
            </td>
            <td class="cell-addr" :title="formatAddressList(node.egressIps)">
              {{ formatAddressList(node.egressIps) }}
            </td>
            <td class="cell-addr" :title="formatAddressList(node.dialAddrs6)">
              {{ formatAddressList(node.dialAddrs6) }}
            </td>
            <td class="cell-addr" :title="formatAddressList(node.egressIps6)">
              {{ formatAddressList(node.egressIps6) }}
            </td>
            <td class="cell-flag">{{ node.trusted ? t('nodes.trustedYes') : t('nodes.trustedNo') }}</td>
            <td class="cell-flag">{{ node.gostOk ? t('nodes.gostOkYes') : t('nodes.gostOkNo') }}</td>
            <td class="cell-compact" :title="node.lastHeartbeatAt ?? ''">
              {{
                node.lastHeartbeatAt
                  ? formatInstant(node.lastHeartbeatAt, timezone, locale)
                  : ''
              }}
            </td>
            <td class="cell-actions">
              <div class="node-actions__row">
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
              </div>
              <p v-if="!node.spkiSha256 && !node.lastHeartbeatAt" class="hint node-actions__hint">
                {{ t('nodes.trustWaitHeartbeat') }}
              </p>
              <p v-else-if="!node.spkiSha256" class="hint node-actions__hint">{{ t('nodes.trustWaitSpki') }}</p>
            </td>
          </tr>
        </tbody>
      </table>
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
          <p v-if="editApiError" class="error">{{ editApiError }}</p>
          <label>
            <span>{{ t('nodes.dialAddrs6') }}</span>
            <textarea v-model="editForm.dialAddrs6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
          </label>
          <label>
            <span>{{ t('nodes.egressIps6') }}</span>
            <textarea v-model="editForm.egressIps6Text" rows="3" :placeholder="t('nodes.ip6ListPlaceholder')" />
          </label>
          <label>
            <span>{{ t('nodes.nodeGroup') }}</span>
            <select v-model="editForm.nodeGroupId">
              <option value="">{{ t('nodeGroups.publicPool') }}</option>
              <option v-for="g in dedicatedGroups" :key="g.id" :value="g.id">
                {{ g.name }}
              </option>
            </select>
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
import {
  buildOperatorNodeAddressBody,
  joinAddressList,
  type OperatorNodeBodyErrorKey,
} from '../operatorNodeBody'
import { nodeGroupSelectValue } from '../publicNodeGroup'
import { copyToClipboard } from '../utils/copyToClipboard'
import { formatAddressList } from '../utils/formatAddressList'
import { formatInstant } from '../utils/formatTime'

const { t, locale } = useI18n()
const router = useRouter()

const title = ref('')
const timezone = ref('UTC')
const creating = ref(false)
const installCommand = ref('')
const copied = ref(false)
const copyFailed = ref(false)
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
const createApiError = ref('')
const editIpListError = ref('')
const editApiError = ref('')
const listLoadError = ref('')
const actionApiError = ref('')

const editForm = reactive({
  name: '',
  dialAddrsText: '',
  egressIpsText: '',
  region: '',
  isp: '',
  dialAddrs6Text: '',
  egressIps6Text: '',
  nodeGroupId: '',
})

const NODE_API_ERROR_CODES = new Set([
  'name_taken',
  'host_taken',
  'dial_addr_taken',
  'address_limit',
  'invalid_body',
  'node_conflict',
  'create_node_failed',
  'patch_node_failed',
])

function nodeApiErrorMessage(code: string, kind: 'create' | 'patch'): string {
  if (NODE_API_ERROR_CODES.has(code)) {
    return t(`nodes.apiErrors.${code}`)
  }
  return t(`nodes.apiErrors.${kind === 'patch' ? 'patch_node_failed' : 'create_node_failed'}`)
}

function nodeActionErrorMessage(code: string): string {
  if (code === 'spki_required') {
    return t('nodes.trustWaitSpki')
  }
  if (code === 'forbidden') {
    return t('nodes.apiErrors.forbidden')
  }
  if (NODE_API_ERROR_CODES.has(code)) {
    return t(`nodes.apiErrors.${code}`)
  }
  return t('nodes.apiErrors.action_failed')
}

function nodeBodyErrorMessage(key: OperatorNodeBodyErrorKey): string {
  switch (key) {
    case 'ipListRequired':
      return t('nodes.ipListRequired')
    case 'ipListMismatch':
      return t('nodes.ipListMismatch')
    case 'ip6ListRequired':
      return t('nodes.ip6ListRequired')
    case 'ip6ListMismatch':
      return t('nodes.ip6ListMismatch')
    case 'addressLimitV4':
      return t('nodes.addressLimitV4')
    case 'addressLimitV6':
      return t('nodes.addressLimitV6')
    case 'addressLimitTotal':
      return t('nodes.addressLimitTotal')
  }
}

function buildNodeAddressBody(
  src: typeof form | typeof editForm,
  setError: (msg: string) => void,
): PatchOperatorNodeBody | null {
  const built = buildOperatorNodeAddressBody(src)
  if (!built.ok) {
    setError(nodeBodyErrorMessage(built.errorKey))
    return null
  }
  return built.body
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
  try {
    const data = await listOperatorNodeGroups()
    groups.value = data.items ?? []
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
    }
  }
}

async function reloadNodes() {
  try {
    const data = await listOperatorNodes()
    nodes.value = data.items ?? []
    listLoadError.value = ''
  } catch (e) {
    if (e instanceof Error && e.message === 'unauthorized') {
      await router.replace('/login')
      return
    }
    listLoadError.value = t('nodes.loadFailed')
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
    title.value = 'Nodes'
  }
  try {
    await reloadGroups()
    await reloadNodes()
    listLoadError.value = ''
  } catch {
    nodes.value = []
    listLoadError.value = t('nodes.loadFailed')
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
  createApiError.value = ''
  installCommand.value = ''
  copied.value = false
  copyFailed.value = false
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
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    createApiError.value = nodeApiErrorMessage(code, 'create')
    creating.value = false
    return
  }
  creating.value = false
  await reloadNodes()
}

async function copyInstall() {
  if (!installCommand.value) {
    return
  }
  copyFailed.value = false
  copied.value = false
  const ok = await copyToClipboard(installCommand.value)
  if (ok) {
    copied.value = true
  } else {
    copyFailed.value = true
  }
}

async function onTrust(nodeID: string) {
  if (busyId.value) {
    return
  }
  busyId.value = nodeID
  actionApiError.value = ''
  try {
    await trustOperatorNode(nodeID)
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    actionApiError.value = nodeActionErrorMessage(code)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reloadNodes()
}

async function onUntrust(nodeID: string) {
  if (busyId.value) {
    return
  }
  busyId.value = nodeID
  actionApiError.value = ''
  try {
    await untrustOperatorNode(nodeID)
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    actionApiError.value = nodeActionErrorMessage(code)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reloadNodes()
}

function openEdit(node: OperatorNode) {
  editingNode.value = node
  editIpListError.value = ''
  editApiError.value = ''
  editForm.name = node.name
  editForm.region = node.region
  editForm.isp = node.isp ?? ''
  editForm.dialAddrsText = joinAddressList(node.dialAddrs)
  editForm.egressIpsText = joinAddressList(node.egressIps)
  editForm.dialAddrs6Text = joinAddressList(node.dialAddrs6)
  editForm.egressIps6Text = joinAddressList(node.egressIps6)
  editForm.nodeGroupId = nodeGroupSelectValue(node.nodeGroupId)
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
  editApiError.value = ''
  try {
    const payload: PatchOperatorNodeBody = { ...body }
    if (editForm.nodeGroupId) {
      payload.nodeGroupId = editForm.nodeGroupId
    }
    await patchOperatorNode(nodeID, payload)
    closeEdit()
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    editApiError.value = nodeApiErrorMessage(code, 'patch')
    savingEdit.value = false
    return
  }
  savingEdit.value = false
  await reloadNodes()
}

async function onDelete(node: OperatorNode) {
  if (busyId.value) {
    return
  }
  if (!window.confirm(t('nodes.deleteConfirm', { name: node.name }))) {
    return
  }
  busyId.value = node.id
  actionApiError.value = ''
  try {
    await deleteOperatorNode(node.id)
  } catch (e) {
    const code = e instanceof Error ? e.message : ''
    actionApiError.value = nodeActionErrorMessage(code)
    busyId.value = ''
    return
  }
  busyId.value = ''
  await reloadNodes()
}
</script>

