<template>
  <AppShell>
    <main id="shield-operator-instance-detail-page" class="page">
      <p>
        <RouterLink to="/operator/instances">{{ t('operatorInstances.backToInstances') }}</RouterLink>
      </p>
      <h1>{{ instance?.name ?? '…' }}</h1>
      <p v-if="instance?.customerEmail || instance?.customerLoginName" class="hint">
        {{ t('operatorInstances.customer') }}:
        {{ customerLoginLabel(instance.customerLoginName, instance.customerEmail) }}
        <span v-if="instance.customerLoginName && instance.customerEmail" class="muted-email">
          ({{ instance.customerEmail }})
        </span>
      </p>
      <p v-if="instance" class="instance-summary hint">
        {{ t('operatorInstances.status') }}: {{ statusLabel(instanceUIStatus(instance)) }}
        ·
        {{ t('operatorInstances.expireAt') }}: {{ formatInstant(instance.expireAt, displayTimezone, locale) }}
      </p>
      <p v-if="lifecycleError" class="error">{{ lifecycleError }}</p>
      <p v-if="instance && (instanceShowsDisable(instance) || instanceShowsEnable(instance))" class="lifecycle-actions">
        <button
          v-if="instanceShowsDisable(instance)"
          type="button"
          :disabled="lifecycleBusy"
          @click="onDetailDisable"
        >
          {{ t('operatorInstances.disable') }}
        </button>
        <button
          v-if="instanceShowsEnable(instance)"
          type="button"
          :disabled="lifecycleBusy"
          @click="onDetailEnable"
        >
          {{ t('operatorInstances.enable') }}
        </button>
      </p>
      <section v-if="instance" class="panel quotas-edit">
        <h2>{{ t('operatorInstances.quotasHeading') }}</h2>
        <p class="hint">{{ t('operatorInstances.editQuotasHint') }}</p>
        <form class="quota-form" @submit.prevent="onSaveQuotas">
          <label>
            {{ t('operatorInstances.expireAt') }}
            <input v-model="quotaForm.expireAtLocal" type="datetime-local" required />
          </label>
          <label>
            {{ t('operatorInstances.deviceLimit') }}
            <input v-model.number="quotaForm.deviceLimit" type="number" min="1" required />
          </label>
          <label>
            {{ t('operatorInstances.bandwidthMbps') }}
            <input v-model.number="quotaForm.bandwidthMbps" type="number" min="1" required />
          </label>
          <label>
            {{ t('operatorInstances.nodeGroup') }}
            <select v-model="quotaForm.nodeGroupId">
              <option value="">{{ t('nodeGroups.publicOnly') }}</option>
              <option v-for="g in dedicatedGroups" :key="g.id" :value="g.id">
                {{ g.name }}
              </option>
            </select>
          </label>
          <p v-if="quotaSaveError" class="error">{{ quotaSaveError }}</p>
          <p v-if="quotaSaveOk" class="success">{{ t('operatorInstances.quotaSaveOk') }}</p>
          <button type="submit" :disabled="savingQuotas">{{ t('operatorInstances.save') }}</button>
        </form>
      </section>
      <InstanceUuidPanel v-if="instance" :instance-id="instance.id" />
      <InstanceIPAccessPanel
        v-if="instance"
        :instance-id="instance.id"
        scope="session"
        audience="operator"
      />
      <InstanceIPAccessPanel
        v-if="instance"
        :instance-id="instance.id"
        scope="nodeIngress"
        audience="operator"
      />
      <section class="keys">
        <h2>{{ t('instances.keysHeading') }}</h2>
        <button type="button" :disabled="creatingKey || !instanceOperational" @click="onCreateKey">
          {{ t('instances.createKey') }}
        </button>
        <p v-if="keyCreateErrorMessage" class="error">{{ keyCreateErrorMessage }}</p>
        <div v-if="revealedKey" class="revealed-key">
          <p class="revealed-key-hint">{{ t('instances.keyRevealWarning') }}</p>
          <input
            ref="revealedKeyInput"
            class="revealed-key-value"
            :value="revealedKey"
            readonly
            @focus="selectRevealedKeyInput"
          />
          <button type="button" class="revealed-key-copy" @click="onCopyRevealedKey">
            {{ keyCopyLabel }}
          </button>
        </div>
        <div v-if="keys.length" class="table-wrap">
        <table class="list">
          <thead>
            <tr>
              <th>{{ t('instances.keyPrefix') }}</th>
              <th>{{ t('instances.keyRevokedAt') }}</th>
              <th>{{ t('instances.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="k in keys" :key="k.id">
              <td>{{ k.prefix }}</td>
              <td>{{ formatRevokedAt(k.revokedAt) }}</td>
              <td>
                <button
                  v-if="!k.revokedAt"
                  type="button"
                  :disabled="revokingKeyId === k.id || !instanceOperational"
                  @click="onRevokeKey(k.id)"
                >
                  {{ t('instances.revokeKey') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        </div>
      </section>
      <section class="rules">
        <h2>{{ t('instances.rulesHeading') }}</h2>
        <p class="hint">{{ t('instances.rulesPortsHint') }}</p>
        <p v-if="ruleSaveNotice" class="rule-notice">{{ ruleSaveNotice }}</p>
        <p v-if="ruleSaveErrorMessage" class="error">{{ ruleSaveErrorMessage }}</p>
        <p
          v-if="instance && (instance.displayStatus ?? instance.status) === 'active' && !rulesEditable"
          class="warn"
        >
          {{ t('instances.rulesPastDueHint') }}
        </p>
        <form
          v-if="rulesEditable"
          class="rule-create"
          @submit.prevent="onCreateRule"
        >
          <label>
            <span>{{ t('instances.ruleName') }}</span>
            <input v-model="newRule.name" type="text" required maxlength="64" />
          </label>
          <label>
            <span>{{ t('instances.ruleLocalPort') }}</span>
            <input v-model.number="newRule.localPort" type="number" min="1024" max="65535" required />
          </label>
          <label>
            <span>{{ t('instances.ruleOriginHost') }}</span>
            <input v-model="newRule.originHost" type="text" required />
          </label>
          <label>
            <span>{{ t('instances.ruleOriginPort') }}</span>
            <input v-model.number="newRule.originPort" type="number" min="1024" max="65535" required />
          </label>
          <button type="submit" :disabled="creatingRule">{{ t('instances.ruleCreate') }}</button>
        </form>
        <p v-if="createRuleError" class="error">{{ createRuleErrorMessage }}</p>
        <div v-if="rules.length" class="table-wrap">
        <table class="list">
          <thead>
            <tr>
              <th>{{ t('instances.ruleName') }}</th>
              <th>{{ t('instances.ruleLocalPort') }}</th>
              <th>{{ t('instances.ruleNodePort') }}</th>
              <th>{{ t('instances.ruleOriginHost') }}</th>
              <th>{{ t('instances.ruleOriginPort') }}</th>
              <th>{{ t('instances.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="rule in rules" :key="rule.id">
              <td>
                <input v-model="edits[rule.id].name" type="text" :disabled="!rulesEditable" />
              </td>
              <td>{{ rule.localPort }}</td>
              <td>{{ rule.nodePort }}</td>
              <td>
                <input
                  v-model="edits[rule.id].originHost"
                  type="text"
                  :disabled="!rulesEditable"
                />
              </td>
              <td>
                <input
                  v-model.number="edits[rule.id].originPort"
                  type="number"
                  min="1024"
                  max="65535"
                  :disabled="!rulesEditable"
                />
              </td>
              <td>
                <button
                  type="button"
                  :disabled="savingRuleId === rule.id || !rulesEditable"
                  @click="onSaveRule(rule)"
                >
                  {{ t('instances.ruleSave') }}
                </button>
                <button
                  type="button"
                  :disabled="deletingRuleId === rule.id || !rulesEditable"
                  @click="onDeleteRule(rule.id)"
                >
                  {{ t('instances.ruleDelete') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        </div>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  createOperatorInstanceKey,
  createOperatorInstanceRule,
  disableOperatorInstance,
  enableOperatorInstance,
  fetchBranding,
  getOperatorInstance,
  listOperatorNodeGroups,
  patchOperatorInstance,
  listOperatorInstanceKeys,
  type OperatorNodeGroup,
  listOperatorInstanceRules,
  revokeOperatorInstanceKey,
  deleteOperatorInstanceRule,
  updateOperatorInstanceRule,
  type InstanceRule,
  type OperatorInstanceDetail,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import InstanceUuidPanel from '../components/InstanceUuidPanel.vue'
import InstanceIPAccessPanel from '../components/InstanceIPAccessPanel.vue'
import { customerLoginLabel } from '../utils/customerDisplay'
import {
  datetimeLocalValueToInstant,
  formatInstant,
  instantToDatetimeLocalValue,
} from '../utils/formatTime'
import { coerceRulePort, parseOriginHostInput, validateRulePorts } from '../utils/ruleForm'
import { copyToClipboard } from '../utils/copyToClipboard'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const instance = ref<OperatorInstanceDetail | null>(null)
const keys = ref<Awaited<ReturnType<typeof listOperatorInstanceKeys>>['items']>([])
const rules = ref<InstanceRule[]>([])
const edits = reactive<Record<string, { name: string; originHost: string; originPort: number }>>({})
const revealedKey = ref('')
const revealedKeyInput = ref<HTMLInputElement | null>(null)
const keyCopyLabel = ref('')
const creatingKey = ref(false)
const lifecycleBusy = ref(false)
const lifecycleError = ref('')
const savingQuotas = ref(false)
const quotaSaveError = ref('')
const quotaSaveOk = ref(false)
const groups = ref<OperatorNodeGroup[]>([])
const dedicatedGroups = computed(() => groups.value.filter((g) => !g.shared))
const quotaForm = reactive({
  expireAtLocal: '',
  deviceLimit: 1,
  bandwidthMbps: 1,
  nodeGroupId: '',
})
const initialNodeGroupId = ref('')
const revokingKeyId = ref('')
const savingRuleId = ref('')
const deletingRuleId = ref('')
const creatingRule = ref(false)
const createRuleError = ref(false)
const createRuleErrorCode = ref('')
const createRuleErrorMessage = computed(() => {
  if (!createRuleError.value) {
    return ''
  }
  const code = createRuleErrorCode.value
  if (code) {
    const key = `instances.ruleError.${code}`
    const msg = t(key)
    if (msg !== key) {
      return msg
    }
  }
  return t('instances.ruleCreateFailed')
})
const newRule = ref({
  name: '',
  localPort: 17000,
  originHost: '',
  originPort: 7000,
})
const ruleSaveNotice = ref('')
const ruleSaveErrorCode = ref('')
const ruleSaveErrorMessage = computed(() => {
  if (!ruleSaveErrorCode.value) {
    return ''
  }
  const code = ruleSaveErrorCode.value
  const key = `instances.ruleError.${code}`
  const msg = t(key)
  if (msg !== key) {
    return msg
  }
  if (code === 'update_rule_failed' || code === 'update_operator_rule_failed') {
    return t('instances.ruleSaveFailed')
  }
  if (code === 'delete_rule_failed' || code === 'delete_operator_rule_failed') {
    return t('instances.ruleDeleteFailed')
  }
  return t('instances.ruleSaveFailed')
})
const displayTimezone = ref('UTC')

const keyCreateErrorCode = ref('')
const keyCreateErrorMessage = computed(() => {
  if (!keyCreateErrorCode.value) {
    return ''
  }
  const code = keyCreateErrorCode.value
  const key = `instances.ruleError.${code}`
  const msg = t(key)
  if (msg !== key) {
    return msg
  }
  if (code === 'revoke_key_failed' || code === 'revoke_operator_key_failed') {
    return t('instances.keyRevokeFailed')
  }
  return t('instances.keyCreateFailed')
})

function instanceUIStatus(row: OperatorInstanceDetail) {
  return row.displayStatus ?? row.status
}

function statusLabel(status: string): string {
  if (status === 'disabled') {
    return t('operatorInstances.statusDisabled')
  }
  if (status === 'expired') {
    return t('operatorInstances.statusExpired')
  }
  return t('operatorInstances.statusActive')
}

function instanceShowsDisable(row: OperatorInstanceDetail): boolean {
  if (row.status !== 'active') {
    return false
  }
  return instanceUIStatus(row) === 'active'
}

function instanceShowsEnable(row: OperatorInstanceDetail): boolean {
  if (row.status === 'disabled' || row.status === 'expired') {
    return true
  }
  if (row.status === 'active') {
    return instanceUIStatus(row) === 'expired'
  }
  return false
}

async function onDetailDisable() {
  if (!instance.value || lifecycleBusy.value) {
    return
  }
  lifecycleBusy.value = true
  lifecycleError.value = ''
  try {
    await disableOperatorInstance(instance.value.id)
  } catch (err) {
    if (err instanceof Error && err.message === 'instance_inactive') {
      lifecycleError.value = t('instances.disableInactive')
    } else {
      lifecycleError.value = t('operatorInstances.saveFailed')
    }
    lifecycleBusy.value = false
    return
  }
  lifecycleBusy.value = false
  try {
    instance.value = await getOperatorInstance(instance.value.id)
  } catch {
    // mutation succeeded; status refresh failed
  }
}

function syncQuotaFormFromInstance() {
  const inst = instance.value
  if (!inst) {
    return
  }
  quotaForm.expireAtLocal = inst.expireAt
    ? instantToDatetimeLocalValue(inst.expireAt, displayTimezone.value)
    : ''
  quotaForm.deviceLimit = inst.deviceLimit
  quotaForm.bandwidthMbps = inst.bandwidthMbps
  quotaForm.nodeGroupId = inst.nodeGroupId ?? ''
  initialNodeGroupId.value = inst.nodeGroupId ?? ''
}

async function onSaveQuotas() {
  if (!instance.value || savingQuotas.value) {
    return
  }
  savingQuotas.value = true
  quotaSaveError.value = ''
  quotaSaveOk.value = false
  try {
    const expireAt = datetimeLocalValueToInstant(quotaForm.expireAtLocal, displayTimezone.value)
    const patchBody: Parameters<typeof patchOperatorInstance>[1] = {
      expireAt,
      deviceLimit: quotaForm.deviceLimit,
      concurrencyLimit: quotaForm.deviceLimit,
      bandwidthMbps: quotaForm.bandwidthMbps,
    }
    const prevGroup = initialNodeGroupId.value
    const nextGroup = quotaForm.nodeGroupId
    if (nextGroup !== prevGroup) {
      if (nextGroup === '') {
        patchBody.clearNodeGroup = true
      } else {
        patchBody.nodeGroupId = nextGroup
      }
    }
    await patchOperatorInstance(instance.value.id, patchBody)
    lifecycleError.value = ''
    quotaSaveOk.value = true
    window.setTimeout(() => {
      quotaSaveOk.value = false
    }, 3000)
  } catch (err) {
    const code = err instanceof Error ? err.message : ''
    if (code === 'instance_cap_reached') {
      quotaSaveError.value = t('instances.enableCapReached')
    } else if (code === 'invalid_body') {
      quotaSaveError.value = t('operatorInstances.saveFailed')
    } else if (code === 'not_found') {
      quotaSaveError.value = t('operatorInstances.deleteNotFound')
    } else {
      quotaSaveError.value = t('operatorInstances.saveFailed')
    }
    savingQuotas.value = false
    return
  }
  savingQuotas.value = false
  try {
    instance.value = await getOperatorInstance(instance.value.id)
    syncQuotaFormFromInstance()
  } catch {
    quotaSaveError.value = t('operatorInstances.quotaReloadFailed')
  }
}

async function onDetailEnable() {
  if (!instance.value || lifecycleBusy.value) {
    return
  }
  lifecycleBusy.value = true
  lifecycleError.value = ''
  try {
    await enableOperatorInstance(instance.value.id)
  } catch (err) {
    if (err instanceof Error && err.message === 'instance_cap_reached') {
      lifecycleError.value = t('instances.enableCapReached')
    } else if (err instanceof Error && err.message === 'instance_expired') {
      lifecycleError.value = t('instances.enableExpired')
    } else if (err instanceof Error && err.message === 'instance_inactive') {
      lifecycleError.value = t('instances.enableInactive')
    } else {
      lifecycleError.value = t('instances.actionFailed')
    }
    lifecycleBusy.value = false
    return
  }
  lifecycleBusy.value = false
  try {
    instance.value = await getOperatorInstance(instance.value.id)
  } catch {
    // mutation succeeded; status refresh failed
  }
}

const instanceOperational = computed(() => {
  const inst = instance.value
  const ui = inst ? (inst.displayStatus ?? inst.status) : ''
  if (!inst || ui !== 'active') {
    return false
  }
  const ms = Date.parse(inst.expireAt)
  if (!Number.isFinite(ms)) {
    return true
  }
  return ms > Date.now()
})

const rulesEditable = instanceOperational

function formatRevokedAt(iso: string | null): string {
  if (!iso) {
    return '—'
  }
  return formatInstant(iso, displayTimezone.value, locale.value)
}

function syncRuleEdits(items: InstanceRule[]) {
  for (const key of Object.keys(edits)) {
    if (!items.some((r) => r.id === key)) {
      delete edits[key]
    }
  }
  for (const rule of items) {
    edits[rule.id] = {
      name: rule.name,
      originHost: rule.originHost,
      originPort: rule.originPort,
    }
  }
}

async function reloadKeys() {
  const id = String(route.params.id)
  const data = await listOperatorInstanceKeys(id)
  keys.value = data.items
}

async function reloadRules() {
  const id = String(route.params.id)
  const data = await listOperatorInstanceRules(id)
  rules.value = data.items
  syncRuleEdits(data.items)
}

onMounted(async () => {
  if (!readToken()) {
    await router.replace('/login')
    return
  }
  try {
    const branding = await fetchBranding()
    document.title = branding.operatorConsoleTitle ?? branding.productName
    displayTimezone.value = branding.timezone?.trim() || 'UTC'
  } catch {
    document.title = 'Shield'
  }
  const id = String(route.params.id)
  try {
    instance.value = await getOperatorInstance(id)
    syncQuotaFormFromInstance()
  } catch {
    await router.replace('/operator/instances')
    return
  }
  try {
    const nodeGroups = await listOperatorNodeGroups()
    groups.value = nodeGroups.items ?? []
  } catch {
    groups.value = []
  }
  try {
    await reloadKeys()
  } catch {
    // instance loaded; keys list may be stale
  }
  try {
    await reloadRules()
  } catch {
    // instance loaded; rules list may be stale
  }
})

async function onCreateKey() {
  if (creatingKey.value || !instance.value) {
    return
  }
  creatingKey.value = true
  keyCreateErrorCode.value = ''
  revealedKey.value = ''
  keyCopyLabel.value = t('instances.keyCopy')
  try {
    const out = await createOperatorInstanceKey(instance.value.id)
    revealedKey.value = out.key
  } catch (e) {
    keyCreateErrorCode.value = e instanceof Error ? e.message : 'create_operator_key_failed'
    creatingKey.value = false
    return
  }
  creatingKey.value = false
  try {
    await reloadKeys()
  } catch {
    // key was created; list refresh failed
  }
}

function selectRevealedKeyInput() {
  const el = revealedKeyInput.value
  if (!el) {
    return
  }
  el.focus()
  el.select()
}

async function onCopyRevealedKey() {
  if (!revealedKey.value) {
    return
  }
  selectRevealedKeyInput()
  const ok = await copyToClipboard(revealedKey.value)
  keyCopyLabel.value = ok ? t('instances.keyCopied') : t('common.copyFailed')
}

async function onRevokeKey(keyID: string) {
  if (revokingKeyId.value || !instance.value) {
    return
  }
  revokingKeyId.value = keyID
  keyCreateErrorCode.value = ''
  try {
    await revokeOperatorInstanceKey(instance.value.id, keyID)
  } catch (e) {
    keyCreateErrorCode.value = e instanceof Error ? e.message : 'revoke_operator_key_failed'
    revokingKeyId.value = ''
    return
  }
  revokingKeyId.value = ''
  try {
    await reloadKeys()
  } catch {
    // revoke succeeded; list refresh failed
  }
}

async function onSaveRule(rule: InstanceRule) {
  if (savingRuleId.value || !instance.value) {
    return
  }
  const draft = edits[rule.id]
  if (!draft) {
    return
  }
  savingRuleId.value = rule.id
  ruleSaveNotice.value = ''
  ruleSaveErrorCode.value = ''
  const beforeLocal = rule.localPort
  const beforeNode = rule.nodePort
  const originHost = draft.originHost.trim()
  try {
    const updated = await updateOperatorInstanceRule(instance.value.id, rule.id, {
      name: draft.name.trim(),
      originHost,
      originPort: draft.originPort,
    })
    const idx = rules.value.findIndex((r) => r.id === rule.id)
    if (idx >= 0) {
      rules.value[idx] = updated
      edits[rule.id] = {
        name: updated.name,
        originHost: updated.originHost,
        originPort: updated.originPort,
      }
    }
    if (updated.localPort === beforeLocal && updated.nodePort === beforeNode) {
      ruleSaveNotice.value = t('instances.ruleSaveSuccess')
    }
  } catch (e) {
    ruleSaveErrorCode.value = e instanceof Error ? e.message : 'update_operator_rule_failed'
  } finally {
    savingRuleId.value = ''
  }
}

async function onCreateRule() {
  if (creatingRule.value || !instance.value) {
    return
  }
  createRuleError.value = false
  createRuleErrorCode.value = ''
  ruleSaveNotice.value = ''
  const parsed = parseOriginHostInput(newRule.value.originHost)
  let originPort = coerceRulePort(newRule.value.originPort)
  if (parsed.port !== undefined) {
    originPort = parsed.port
  }
  const portErr = validateRulePorts(newRule.value.localPort, originPort)
  if (portErr || !newRule.value.name.trim() || !parsed.host.trim()) {
    createRuleError.value = true
    createRuleErrorCode.value = portErr ?? 'invalid_body'
    return
  }
  creatingRule.value = true
  try {
    await createOperatorInstanceRule(instance.value.id, {
      name: newRule.value.name.trim(),
      localPort: coerceRulePort(newRule.value.localPort),
      originHost: parsed.host,
      originPort,
    })
    newRule.value.name = ''
    ruleSaveNotice.value = t('instances.ruleSaveSuccess')
  } catch (e) {
    createRuleError.value = true
    createRuleErrorCode.value = e instanceof Error ? e.message : ''
    creatingRule.value = false
    return
  }
  creatingRule.value = false
  try {
    await reloadRules()
  } catch {
    // rule created; list refresh failed
  }
}

async function onDeleteRule(ruleID: string) {
  if (deletingRuleId.value || !instance.value) {
    return
  }
  if (!window.confirm(t('instances.ruleDeleteConfirm'))) {
    return
  }
  deletingRuleId.value = ruleID
  ruleSaveErrorCode.value = ''
  try {
    await deleteOperatorInstanceRule(instance.value.id, ruleID)
  } catch (e) {
    ruleSaveErrorCode.value = e instanceof Error ? e.message : 'delete_operator_rule_failed'
    deletingRuleId.value = ''
    return
  }
  deletingRuleId.value = ''
  try {
    await reloadRules()
  } catch {
    // delete succeeded; list refresh failed
  }
}
</script>

<style scoped>
.page {
  padding: 1rem 2rem 2rem;
  font-family: system-ui, sans-serif;
}
.hint {
  color: #444;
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
.list input[type='text'],
.list input[type='number'] {
  width: 100%;
  min-width: 6rem;
  box-sizing: border-box;
}
.revealed-key {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #fff3cd;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}
.revealed-key-hint {
  margin: 0;
}
.revealed-key-value {
  width: 100%;
  box-sizing: border-box;
  font-family: ui-monospace, monospace;
  font-size: 0.95rem;
  word-break: break-all;
}
.revealed-key-copy {
  margin-top: 0.25rem;
}
.rule-notice {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #d1e7dd;
}
.rules {
  margin-top: 2rem;
}
.rule-create {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: flex-end;
  margin: 1rem 0;
}
.rule-create label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.rule-create input {
  min-width: 8rem;
}
.error {
  color: #b00020;
}
</style>