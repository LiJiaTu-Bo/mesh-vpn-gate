<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 32 })
</script>

<template>
  <img
    src="/logo.png"
    :width="size"
    :height="size"
    alt="MeshGate"
    draggable="false"
    class="shrink-0 rounded-[22%] object-cover select-none"
  />
</template>
