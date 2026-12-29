<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { persistLocale, type ShieldLocale } from '../i18n/locale'

const { locale } = useI18n()

const options: { value: ShieldLocale; label: string }[] = [
  { value: 'zh-Hans', label: '简' },
  { value: 'zh-Hant', label: '繁' },
  { value: 'en', label: 'EN' },
]

function choose(value: ShieldLocale) {
  locale.value = value
  persistLocale(value)
}
</script>

<template>
  <div class="locale-switcher" role="group" :aria-label="'locale'">
    <button
      v-for="opt in options"
      :key="opt.value"
      type="button"
      :class="{ active: locale === opt.value }"
      @click="choose(opt.value)"
    >
      {{ opt.label }}
    </button>
  </div>
</template>

