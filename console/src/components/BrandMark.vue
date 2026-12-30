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
      v-if="branding.logoUrl && !logoFailed"
      class="logo"
      :src="branding.logoUrl"
      :alt="branding.productName"
      @error="onLogoError"
    />
    <p v-else class="product-name">{{ branding.productName }}</p>
  </div>
</template>

