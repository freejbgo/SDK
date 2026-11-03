<template>
  <main id="shield-unknown-page" class="page">
    <p>{{ t('common.unknownRoute') }}</p>
  </main>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<style scoped>
.page {
  padding: 2rem;
  font-family: system-ui, sans-serif;
}
</style>
