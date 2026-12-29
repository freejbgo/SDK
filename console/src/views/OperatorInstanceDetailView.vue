<template>
  <AppShell>
    <main id="shield-operator-instance-detail-page" class="page">
      <p>
        <RouterLink to="/operator/instances">{{ t('operatorInstances.backToInstances') }}</RouterLink>
      </p>
      <h1>{{ instance?.name ?? '…' }}</h1>
      <p v-if="instance?.customerEmail" class="hint">
        {{ t('operatorInstances.customerEmail') }}: {{ instance.customerEmail }}
      </p>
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
                  :disabled="revokingKeyId === k.id || instance?.status !== 'active'"
                  @click="onRevokeKey(k.id)"
                >
                  {{ t('instances.revokeKey') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
      <section class="rules">
        <h2>{{ t('instances.rulesHeading') }}</h2>
        <p v-if="ruleSaveNotice" class="rule-notice">{{ ruleSaveNotice }}</p>
        <table v-if="rules.length" class="list">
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
                <input v-model="edits[rule.id].name" type="text" :disabled="instance?.status !== 'active'" />
              </td>
              <td>{{ rule.localPort }}</td>
              <td>{{ rule.nodePort }}</td>
              <td>
                <input
                  v-model="edits[rule.id].originHost"
                  type="text"
                  :disabled="instance?.status !== 'active'"
                />
              </td>
              <td>
                <input
                  v-model.number="edits[rule.id].originPort"
                  type="number"
                  min="1024"
                  max="65535"
                  :disabled="instance?.status !== 'active'"
                />
              </td>
              <td>
                <button
                  type="button"
                  :disabled="savingRuleId === rule.id || instance?.status !== 'active'"
                  @click="onSaveRule(rule)"
                >
                  {{ t('instances.ruleSave') }}
                </button>
                <button
                  type="button"
                  :disabled="deletingRuleId === rule.id || instance?.status !== 'active'"
                  @click="onDeleteRule(rule.id)"
                >
                  {{ t('instances.ruleDelete') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  createOperatorInstanceKey,
  fetchBranding,
  getOperatorInstance,
  listOperatorInstanceKeys,
  listOperatorInstanceRules,
  revokeOperatorInstanceKey,
  deleteOperatorInstanceRule,
  updateOperatorInstanceRule,
  type InstanceRule,
  type OperatorInstanceDetail,
} from '../api/client'
import { readToken } from '../auth/session'
import AppShell from '../components/AppShell.vue'
import { formatInstant } from '../utils/formatTime'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const instance = ref<OperatorInstanceDetail | null>(null)
const keys = ref<Awaited<ReturnType<typeof listOperatorInstanceKeys>>['items']>([])
const rules = ref<InstanceRule[]>([])
const edits = reactive<Record<string, { name: string; originHost: string; originPort: number }>>({})
const revealedKey = ref('')
const creatingKey = ref(false)
const revokingKeyId = ref('')
const savingRuleId = ref('')
const deletingRuleId = ref('')
const ruleSaveNotice = ref('')
const displayTimezone = ref('UTC')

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
    await reloadKeys()
    await reloadRules()
  } catch {
    await router.replace('/operator/instances')
  }
})

async function onCreateKey() {
  if (creatingKey.value || !instance.value) {
    return
  }
  creatingKey.value = true
  revealedKey.value = ''
  try {
    const out = await createOperatorInstanceKey(instance.value.id)
    revealedKey.value = out.key
    await reloadKeys()
  } finally {
    creatingKey.value = false
  }
}

async function onRevokeKey(keyID: string) {
  if (revokingKeyId.value || !instance.value) {
    return
  }
  revokingKeyId.value = keyID
  try {
    await revokeOperatorInstanceKey(instance.value.id, keyID)
    await reloadKeys()
  } finally {
    revokingKeyId.value = ''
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
  } finally {
    savingRuleId.value = ''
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
  try {
    await deleteOperatorInstanceRule(instance.value.id, ruleID)
    await reloadRules()
  } finally {
    deletingRuleId.value = ''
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
  word-break: break-all;
}
.rule-notice {
  margin-top: 1rem;
  padding: 0.75rem;
  background: #d1e7dd;
}
.rules {
  margin-top: 2rem;
}
</style>