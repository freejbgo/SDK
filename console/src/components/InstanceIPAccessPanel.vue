<template>
  <section v-if="form" class="instance-ip-access">
    <h2>{{ t(titleKey) }}</h2>
    <p class="hint">{{ t(hintKey) }}</p>
    <p v-if="form.mode === 'inherit' && form.inheritsPlatform" class="hint platform-summary">
      {{ t('ipAccess.instanceInheritSummary', { mode: platformModeLabel(form.platformMode) }) }}
    </p>
    <details
      v-if="form.mode === 'inherit' && form.inheritsPlatform && platformHasRules"
      class="platform-effective"
    >
      <summary>{{ t('ipAccess.platformPolicyDetail') }}</summary>
      <p v-if="platformEntriesPreview" class="mono">{{ platformEntriesPreview }}</p>
      <p v-if="platformGeoPreview" class="hint">{{ t('ipAccess.geoRegions') }}: {{ platformGeoPreview }}</p>
    </details>
    <form @submit.prevent="onSave">
      <label>
        <span>{{ t('ipAccess.mode') }}</span>
        <select v-model="form.mode">
          <option value="inherit">{{ t('ipAccess.modeInherit') }}</option>
          <option value="open">{{ t('ipAccess.modeOpen') }}</option>
          <option value="blacklist">{{ t('ipAccess.modeBlacklist') }}</option>
          <option value="whitelist">{{ t('ipAccess.modeWhitelist') }}</option>
        </select>
      </label>
      <template v-if="form.mode === 'blacklist' || form.mode === 'whitelist'">
        <label>
          <span>{{ t('ipAccess.entries') }}</span>
          <textarea v-model="entriesText" rows="5" :placeholder="t('ipAccess.entriesPlaceholder')" />
        </label>
        <div v-if="continents.length" class="geo-panel">
          <span class="geo-heading">{{ t('ipAccess.geoRegions') }}</span>
          <details v-for="cont in continents" :key="cont.code" class="geo-continent">
            <summary>
              <label class="inline-check" @click.stop>
                <input
                  type="checkbox"
                  :checked="geoPick.has(cont.regionCode)"
                  @change="toggleRegion(cont.regionCode, ($event.target as HTMLInputElement).checked)"
                />
                {{ continentLabel(cont.code) }}
              </label>
            </summary>
            <p class="geo-countries">
              <label v-for="c in cont.countries" :key="c.regionCode" class="country-check">
                <input
                  type="checkbox"
                  :checked="geoPick.has(c.regionCode)"
                  @change="toggleRegion(c.regionCode, ($event.target as HTMLInputElement).checked)"
                />
                {{ countryLabel(c.code) }}
              </label>
            </p>
          </details>
        </div>
      </template>
      <p v-if="error" class="error">{{ error }}</p>
      <p v-if="saved" class="success">{{ t('ipAccess.saved') }}</p>
      <button type="submit" class="primary" :disabled="saving">{{ t('ipAccess.save') }}</button>
    </form>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getInstanceScopedIPAccess,
  getIPAccessGeoCatalog,
  saveInstanceScopedIPAccess,
  type GeoContinent,
  type InstanceIPAccessAudience,
  type InstanceIPAccessScopeKind,
  type InstanceSessionIPAccess,
} from '../api/client'

const props = defineProps<{
  instanceId: string
  scope: InstanceIPAccessScopeKind
  audience: InstanceIPAccessAudience
}>()

const { t, locale } = useI18n()
const form = ref<InstanceSessionIPAccess | null>(null)
const continents = ref<GeoContinent[]>([])
const entriesText = ref('')
const geoPick = ref(new Set<string>())
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const titleKey = computed(() =>
  props.scope === 'session' ? 'ipAccess.instanceSessionTitle' : 'ipAccess.instanceNodeIngressTitle',
)
const hintKey = computed(() =>
  props.scope === 'session' ? 'ipAccess.instanceSessionHint' : 'ipAccess.instanceNodeIngressHint',
)

function linesToEntries(text: string): string[] {
  return text
    .split(/\n/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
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

const platformHasRules = computed(() => {
  const f = form.value
  if (!f?.inheritsPlatform) return false
  const pm = f.platformMode
  return pm === 'blacklist' || pm === 'whitelist'
})

const platformEntriesPreview = computed(() => (form.value?.platformEntries ?? []).join('\n'))

const platformGeoPreview = computed(() => (form.value?.platformGeoRegions ?? []).join(', '))

function platformModeLabel(mode: string | undefined): string {
  if (mode === 'blacklist') return t('ipAccess.modeBlacklist')
  if (mode === 'whitelist') return t('ipAccess.modeWhitelist')
  if (mode === 'open') return t('ipAccess.modeOpen')
  return mode ?? '—'
}

function toggleRegion(regionCode: string, on: boolean) {
  const next = new Set(geoPick.value)
  if (on) next.add(regionCode)
  else next.delete(regionCode)
  geoPick.value = next
}

onMounted(async () => {
  try {
    const [data, catalog] = await Promise.all([
      getInstanceScopedIPAccess(props.instanceId, props.scope, props.audience),
      getIPAccessGeoCatalog(props.audience),
    ])
    form.value = data
    continents.value = catalog.continents
    entriesText.value = (data.entries ?? []).join('\n')
    geoPick.value = new Set(data.geoRegions ?? [])
  } catch {
    error.value = t('ipAccess.loadFailed')
  }
})

async function onSave() {
  if (!form.value) return
  saving.value = true
  saved.value = false
  error.value = ''
  const mode = form.value.mode
  const restricts = mode === 'blacklist' || mode === 'whitelist'
  const payload: InstanceSessionIPAccess = {
    mode,
    entries: restricts ? linesToEntries(entriesText.value) : [],
    geoRegions: restricts ? [...geoPick.value] : [],
  }
  try {
    await saveInstanceScopedIPAccess(props.instanceId, props.scope, props.audience, payload)
    saved.value = true
  } catch (e) {
    error.value =
      e instanceof Error && e.message === 'invalid_body' ? t('ipAccess.invalid') : t('ipAccess.saveFailed')
    saving.value = false
    return
  }
  try {
    const data = await getInstanceScopedIPAccess(props.instanceId, props.scope, props.audience)
    form.value = data
    entriesText.value = (data.entries ?? []).join('\n')
    geoPick.value = new Set(data.geoRegions ?? [])
  } catch {
    error.value = t('ipAccess.reloadAfterSaveFailed')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.instance-ip-access {
  margin: 1.5rem 0;
}
.platform-summary {
  font-style: italic;
}
.platform-effective {
  margin: 0.5rem 0 1rem;
  font-size: 0.92rem;
}
.mono {
  white-space: pre-wrap;
  font-family: ui-monospace, monospace;
  font-size: 0.85rem;
}
.geo-panel {
  margin-top: 0.75rem;
  border: 1px solid var(--border, #ddd);
  border-radius: 6px;
  padding: 0.75rem;
  max-height: 240px;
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
</style>