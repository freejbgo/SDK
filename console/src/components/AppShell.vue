<script setup lang="ts">
import { useLogout } from '../composables/useLogout'

const { logout, label } = useLogout()
</script>

<template>
  <div class="shell">
    <header class="top">
      <button type="button" class="logout" @click="logout">{{ label }}</button>
    </header>
    <slot />
  </div>
</template>

<style scoped>
.top {
  display: flex;
  justify-content: flex-end;
  padding: 0.75rem 1rem;
  font-family: system-ui, sans-serif;
}
.logout {
  cursor: pointer;
}
</style>
