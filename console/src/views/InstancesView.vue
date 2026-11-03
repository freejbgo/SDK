<template>
  <AppShell>
    <main id="shield-instances-page" class="page">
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
    title.value = branding.customerConsoleTitle ?? branding.productName
    document.title = branding.customerConsoleTitle ?? branding.browserTitle
  } catch {
    title.value = 'Instances'
  }
})
</script>

<style scoped>
.page {
  padding: 2rem;
  font-family: system-ui, sans-serif;
}
</style>
