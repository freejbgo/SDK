<script setup lang="ts">
import { ref } from 'vue'
import type { Branding } from '../api/client'

defineProps<{
  branding: Branding | null
}>()

const logoFailed = ref(false)

function onLogoError() {
  logoFailed.value = true
}
</script>

<template>
  <div v-if="branding" class="brand-mark">
    <img
      v-if="!logoFailed"
      class="logo"
      :src="branding.logoUrl"
      :alt="branding.productName"
      @error="onLogoError"
    />
    <p v-else class="product-name">{{ branding.productName }}</p>
  </div>
</template>

<style scoped>
.brand-mark {
  margin-bottom: 0.75rem;
}
.logo {
  max-height: 4rem;
}
.product-name {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 600;
}
</style>
