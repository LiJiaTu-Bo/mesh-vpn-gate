<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 32 })
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 40 40"
    fill="none"
    aria-hidden="true"
    class="shrink-0 rounded-[22%]"
  >
    <rect width="40" height="40" fill="#0B1120" />
    <path
      d="M20 7.5L30.8 13.75V26.25L20 32.5L9.2 26.25V13.75L20 7.5Z"
      stroke="#38BDF8"
      stroke-width="2.2"
      stroke-linejoin="round"
    />
    <path
      d="M20 12.2V20M20 20L13.4 23.9M20 20L26.6 23.9"
      stroke="#60A5FA"
      stroke-width="1.8"
      stroke-linecap="round"
      opacity="0.88"
    />
    <circle cx="20" cy="12" r="2.2" fill="#38BDF8" />
    <circle cx="13.2" cy="24" r="2.2" fill="#38BDF8" />
    <circle cx="26.8" cy="24" r="2.2" fill="#38BDF8" />
    <circle cx="20" cy="20" r="3.4" fill="#10B981" stroke="#0B1120" stroke-width="1.2" />
  </svg>
</template>
