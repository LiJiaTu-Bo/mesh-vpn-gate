<script setup lang="ts">
import { driverToneClass } from '../utils/format'

defineProps<{ driver: string }>()
</script>

<template>
  <div
    :class="driverToneClass(driver)"
    class="w-8 h-8 rounded-lg border flex items-center justify-center shrink-0"
  >
    <svg
      v-if="driver === 'openconnect'"
      class="w-4 h-4"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      stroke-width="1.9"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="8" />
      <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
    </svg>
    <svg
      v-else-if="driver === 'external_agent'"
      class="w-4 h-4"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      stroke-width="1.9"
      aria-hidden="true"
    >
      <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
      <path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4" />
    </svg>
    <svg
      v-else-if="driver === 'easyconnect'"
      class="w-4 h-4"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      stroke-width="2"
      aria-hidden="true"
    >
      <path stroke-linecap="round" stroke-linejoin="round" d="M6 8h10l-4 4h6l-6 5" />
    </svg>
    <svg
      v-else
      class="w-4 h-4"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      stroke-width="1.9"
      aria-hidden="true"
    >
      <rect x="4" y="5" width="16" height="14" rx="3" />
      <path stroke-linecap="round" d="M8 12h8" />
    </svg>
  </div>
</template>
