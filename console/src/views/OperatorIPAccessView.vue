<template>
  <AppShell>
    <main class="page">
      <header class="page-header">
        <h1>{{ t('ipAccess.title') }}</h1>
        <p class="hint">{{ t('ipAccess.intro') }}</p>
      </header>
      <form v-if="form" class="panel form-grid" @submit.prevent="onSave">
        <section v-for="block in blocks" :key="block.key" class="ip-block">
          <h2>{{ t(block.titleKey) }}</h2>
          <p class="hint">{{ t(block.hintKey) }}</p>
          <label>
            <span>{{ t('ipAccess.mode') }}</span>
            <select v-model="form[block.key].mode">
              <option value="open">{{ t('ipAccess.modeOpen') }}</option>
              <option value="blacklist">{{ t('ipAccess.modeBlacklist') }}</option>
              <option value="whitelist">{{ t('ipAccess.modeWhitelist') }}</option>
            </select>
          </label>
          <label>
            <span>{{ t('ipAccess.entries') }}</span>
            <textarea
              v-model="blockText[block.key]"
              rows="6"
              :placeholder="t('ipAccess.entriesPlaceholder')"
            />
          </label>
        </section>
        <p v-if="error" class="error">{{ error }}</p>
        <p v-if="saved" class="success">{{ t('ipAccess.saved') }}</p>
        <button type="submit" class="primary" :disabled="saving">{{ t('ipAccess.save') }}</button>
      </form>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppShell from '../components/AppShell.vue'
import {
  getOperatorIPAccess,
  saveOperatorIPAccess,
  type IPAccessScope,
  type OperatorIPAccess,
} from '../api/client'

const { t } = useI18n()
const form = ref<OperatorIPAccess | null>(null)
const blockText = reactive<Record<'control' | 'session' | 'nodeIngress', string>>({
  control: '',
  session: '',
  nodeIngress: '',
})
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const blocks = [
  { key: 'control' as const, titleKey: 'ipAccess.controlTitle', hintKey: 'ipAccess.controlHint' },
  { key: 'session' as const, titleKey: 'ipAccess.sessionTitle', hintKey: 'ipAccess.sessionHint' },
  { key: 'nodeIngress' as const, titleKey: 'ipAccess.nodeTitle', hintKey: 'ipAccess.nodeHint' },
]

function linesToEntries(text: string): string[] {
  return text
    .split(/\n/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

function entriesToLines(scope: IPAccessScope): string {
  return (scope.entries ?? []).join('\n')
}

onMounted(async () => {
  try {
    const data = await getOperatorIPAccess()
    form.value = data
    blockText.control = entriesToLines(data.control)
    blockText.session = entriesToLines(data.session)
    blockText.nodeIngress = entriesToLines(data.nodeIngress)
  } catch {
    error.value = t('ipAccess.loadFailed')
  }
})

async function onSave() {
  if (!form.value) return
  saving.value = true
  saved.value = false
  error.value = ''
  const payload: OperatorIPAccess = {
    control: {
      mode: form.value.control.mode,
      entries: linesToEntries(blockText.control),
    },
    session: {
      mode: form.value.session.mode,
      entries: linesToEntries(blockText.session),
    },
    nodeIngress: {
      mode: form.value.nodeIngress.mode,
      entries: linesToEntries(blockText.nodeIngress),
    },
  }
  try {
    await saveOperatorIPAccess(payload)
    saved.value = true
    form.value = payload
  } catch (e) {
    error.value = e instanceof Error && e.message === 'invalid_body' ? t('ipAccess.invalid') : t('ipAccess.saveFailed')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.ip-block {
  border-top: 1px solid var(--border, #333);
  padding-top: 1rem;
  margin-top: 1rem;
}
.success {
  color: var(--ok, #2a8);
}
</style>