<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchBranding, type Branding } from '../api/client'
import { buildSiteFooterText } from '../utils/siteFooter'

const branding = ref<Branding | null>(null)

const text = computed(() => {
  if (!branding.value) {
    return ''
  }
  return buildSiteFooterText(branding.value)
})

onMounted(async () => {
  try {
    branding.value = await fetchBranding()
  } catch {
    branding.value = null
  }
})
</script>

<template>
  <footer v-if="text" class="site-footer">{{ text }}</footer>
</template>

<style scoped>
.site-footer {
  margin-top: 2rem;
  padding: 1rem;
  text-align: center;
  font-size: 0.9rem;
  color: #555;
  font-family: system-ui, sans-serif;
}
</style>
