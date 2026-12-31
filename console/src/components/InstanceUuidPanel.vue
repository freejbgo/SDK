<template>
  <section v-if="instanceId" class="instance-uuid">
    <h2>{{ t('instances.uuidHeading') }}</h2>
    <p class="hint">{{ t('instances.uuidHint') }}</p>
    <input
      ref="uuidInput"
      class="instance-uuid-value"
      :value="instanceId"
      readonly
      :aria-label="t('instances.uuidHeading')"
      @focus="selectUuidInput"
    />
    <button type="button" class="instance-uuid-copy" @click="onCopyUuid">
      {{ copyLabel }}
    </button>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { copyToClipboard } from '../utils/copyToClipboard'

const props = defineProps<{
  instanceId: string
}>()

const { t } = useI18n()
const uuidInput = ref<HTMLInputElement | null>(null)
const copyLabel = ref(t('instances.uuidCopy'))

watch(
  () => props.instanceId,
  () => {
    copyLabel.value = t('instances.uuidCopy')
  },
)

function selectUuidInput() {
  const el = uuidInput.value
  if (!el) {
    return
  }
  el.focus()
  el.select()
}

async function onCopyUuid() {
  if (!props.instanceId) {
    return
  }
  selectUuidInput()
  const ok = await copyToClipboard(props.instanceId)
  copyLabel.value = ok ? t('instances.keyCopied') : t('common.copyFailed')
}
</script>

<style scoped>
.instance-uuid {
  margin-top: 1.25rem;
  padding: 0.75rem;
  background: #f0f4f8;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
  max-width: 40rem;
}
.instance-uuid-value {
  width: 100%;
  box-sizing: border-box;
  font-family: ui-monospace, monospace;
  font-size: 0.95rem;
  word-break: break-all;
}
.instance-uuid-copy {
  margin-top: 0.25rem;
}
.hint {
  margin: 0;
}
</style>