<template>
  <AppShell>
    <main id="shield-operator-nodes-page" class="page">
      <h1>{{ title }}</h1>
    </main>
  </AppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchBranding } from '../api/client'
import AppShell from '../components/AppShell.vue'

const title = ref('')

onMounted(async () => {
  try {
    const branding = await fetchBranding()
    title.value = branding.operatorConsoleTitle ?? branding.productName
    document.title = branding.operatorConsoleTitle ?? branding.browserTitle
  } catch {
    title.value = 'Nodes'
  }
})
</script>

<style scoped>
.page {
  padding: 2rem;
  font-family: system-ui, sans-serif;
}
</style>
