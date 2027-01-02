<template>
  <AppShell>
    <main class="page">
      <header class="page-header">
        <h1>{{ t('ipAccess.title') }}</h1>
        <p class="hint">{{ t('ipAccess.intro') }}</p>
        <p class="hint">{{ t('ipAccess.scopesNote') }}</p>
        <p class="hint">{{ t('ipAccess.geoHint') }}</p>
        <p v-if="!continents.length" class="warn">{{ t('ipAccess.geoCatalogEmpty') }}</p>
      </header>
      <form v-if="form" class="panel form-grid" @submit.prevent="onSave">
        <section v-for="block in blocks" :key="block.key" class="ip-block">
          <h2>{{ t(block.titleKey) }}</h2>
          <p class="hint">{{ t(block.hintKey) }}</p>
          <p class="hint effective">{{ scopeSummary(block.key) }}</p>
          <label>
            <span>{{ t('ipAccess.mode') }}</span>
            <select v-model="form[block.key].mode">
              <option value="open">{{ t('ipAccess.modeOpen') }}</option>
              <option value="blacklist">{{ t('ipAccess.modeBlacklist') }}</option>
              <option value="whitelist">{{ t('ipAccess.modeWhitelist') }}</option>
            </select>
          </label>
          <template v-if="form[block.key].mode === 'blacklist' || form[block.key].mode === 'whitelist'">
          <label>
            <span>{{ t('ipAccess.entries') }}</span>
            <textarea
              v-model="blockText[block.key]"
              rows="6"
              :placeholder="t('ipAccess.entriesPlaceholder')"
            />
          </label>
          <div class="geo-panel" v-if="continents.length">
            <span class="geo-heading">{{ t('ipAccess.geoRegions') }}</span>
            <details v-for="cont in continents" :key="cont.code" class="geo-continent">
              <summary>
                <label class="inline-check" @click.stop>
                  <input
                    type="checkbox"
                    :checked="isRegionPicked(block.key, cont.regionCode)"
                    @change="toggleRegion(block.key, cont.regionCode, ($event.target as HTMLInputElement).checked)"
                  />
                  {{ continentLabel(cont.code) }}
                </label>
              </summary>
              <p class="geo-countries">
                <label
                  v-for="c in cont.countries"
                  :key="c.regionCode"
                  class="country-check"
                >
                  <input
                    type="checkbox"
                    :checked="isRegionPicked(block.key, c.regionCode)"
                    @change="toggleRegion(block.key, c.regionCode, ($event.target as HTMLInputElement).checked)"
                  />
                  {{ countryLabel(c.code) }}
                </label>
              </p>
            </details>
          </div>
          <p
            v-if="form[block.key].mode === 'whitelist' && isScopeRestrictEmpty(block.key)"
            class="warn"
          >
            {{ t('ipAccess.whitelistEmptyWarn') }}
          </p>
          </template>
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
  getOperatorIPAccessGeoCatalog,
  saveOperatorIPAccess,
  type GeoContinent,
  type IPAccessScope,
  type OperatorIPAccess,
} from '../api/client'

const { t, locale } = useI18n()
const form = ref<OperatorIPAccess | null>(null)
const continents = ref<GeoContinent[]>([])
const blockText = reactive<Record<'control' | 'session' | 'nodeIngress', string>>({
  control: '',
  session: '',
  nodeIngress: '',
})
const geoPick = reactive<Record<'control' | 'session' | 'nodeIngress', Set<string>>>({
  control: new Set(),
  session: new Set(),
  nodeIngress: new Set(),
})
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const blocks = [
  { key: 'control' as const, titleKey: 'ipAccess.controlTitle', hintKey: 'ipAccess.controlHint' },
  { key: 'session' as const, titleKey: 'ipAccess.sessionTitle', hintKey: 'ipAccess.sessionHint' },
  { key: 'nodeIngress' as const, titleKey: 'ipAccess.nodeTitle', hintKey: 'ipAccess.nodeHint' },
]

const scopeKeys = ['control', 'session', 'nodeIngress'] as const

function linesToEntries(text: string): string[] {
  return text
    .split(/\n/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

function entriesToLines(scope: IPAccessScope): string {
  return (scope.entries ?? []).join('\n')
}

function loadGeoFromScope(key: (typeof scopeKeys)[number], scope: IPAccessScope) {
  const set = new Set<string>()
  for (const code of scope.geoRegions ?? []) {
    if (code) set.add(code)
  }
  geoPick[key] = set
}

function isRegionPicked(key: (typeof scopeKeys)[number], regionCode: string): boolean {
  return geoPick[key].has(regionCode)
}

function toggleRegion(key: (typeof scopeKeys)[number], regionCode: string, on: boolean) {
  const next = new Set(geoPick[key])
  if (on) next.add(regionCode)
  else next.delete(regionCode)
  geoPick[key] = next
}

function isScopeRestrictEmpty(key: (typeof scopeKeys)[number]): boolean {
  return linesToEntries(blockText[key]).length === 0 && geoPick[key].size === 0
}

function scopeSummary(key: (typeof scopeKeys)[number]): string {
  if (!form.value) return ''
  const mode = form.value[key].mode
  if (mode === 'open') return t('ipAccess.summaryOpen')
  const nIp = linesToEntries(blockText[key]).length
  const nGeo = geoPick[key].size
  if (mode === 'blacklist') {
    return t('ipAccess.summaryBlacklist', { ip: nIp, geo: nGeo })
  }
  return t('ipAccess.summaryWhitelist', { ip: nIp, geo: nGeo })
}

function continentLabel(code: string): string {
  const k = `ipAccess.continents.${code}`
  const translated = t(k)
  return translated !== k ? translated : code
}

function countryLabel(code: string): string {
  const special = t(`ipAccess.countries.${code}`)
  if (special !== `ipAccess.countries.${code}`) return special
  try {
    const dn = new Intl.DisplayNames([locale.value], { type: 'region' })
    return dn.of(code) ?? code
  } catch {
    return code
  }
}

onMounted(async () => {
  try {
    const [data, catalog] = await Promise.all([getOperatorIPAccess(), getOperatorIPAccessGeoCatalog()])
    form.value = data
    continents.value = catalog.continents
    blockText.control = entriesToLines(data.control)
    blockText.session = entriesToLines(data.session)
    blockText.nodeIngress = entriesToLines(data.nodeIngress)
    for (const key of scopeKeys) {
      loadGeoFromScope(key, data[key])
    }
  } catch {
    error.value = t('ipAccess.loadFailed')
  }
})

function scopePayload(
  mode: IPAccessScope['mode'],
  text: string,
  geo: Set<string>,
): IPAccessScope {
  if (mode !== 'blacklist' && mode !== 'whitelist') {
    return { mode, entries: [], geoRegions: [] }
  }
  return { mode, entries: linesToEntries(text), geoRegions: [...geo] }
}

async function onSave() {
  if (!form.value) return
  saving.value = true
  saved.value = false
  error.value = ''
  const payload: OperatorIPAccess = {
    control: scopePayload(form.value.control.mode, blockText.control, geoPick.control),
    session: scopePayload(form.value.session.mode, blockText.session, geoPick.session),
    nodeIngress: scopePayload(form.value.nodeIngress.mode, blockText.nodeIngress, geoPick.nodeIngress),
  }
  try {
    await saveOperatorIPAccess(payload)
    saved.value = true
  } catch (e) {
    error.value = e instanceof Error && e.message === 'invalid_body' ? t('ipAccess.invalid') : t('ipAccess.saveFailed')
    saving.value = false
    return
  }
  try {
    const data = await getOperatorIPAccess()
    form.value = data
    blockText.control = entriesToLines(data.control)
    blockText.session = entriesToLines(data.session)
    blockText.nodeIngress = entriesToLines(data.nodeIngress)
    for (const key of scopeKeys) {
      loadGeoFromScope(key, data[key])
    }
  } catch {
    error.value = t('ipAccess.reloadAfterSaveFailed')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.ip-block {
  margin-bottom: 1.5rem;
}
.geo-panel {
  margin-top: 0.75rem;
  border: 1px solid var(--border, #ddd);
  border-radius: 6px;
  padding: 0.75rem;
  max-height: 280px;
  overflow: auto;
}
.geo-heading {
  display: block;
  font-weight: 600;
  margin-bottom: 0.5rem;
}
.geo-continent {
  margin-bottom: 0.35rem;
}
.geo-countries {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem 0.75rem;
  margin: 0.35rem 0 0.5rem 1rem;
}
.country-check,
.inline-check {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.9rem;
}
.effective {
  font-size: 0.92rem;
  color: var(--muted, #555);
}
.warn {
  color: var(--warn, #a66300);
  font-size: 0.92rem;
}
</style>