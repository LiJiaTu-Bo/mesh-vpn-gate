<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    subtitle?: string
    maxWidth?: string
  }>(),
  { maxWidth: 'max-w-lg' }
)

const emit = defineEmits<{ close: [] }>()

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) window.addEventListener('keydown', onKeydown)
    else window.removeEventListener('keydown', onKeydown)
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      @click.self="emit('close')"
      class="fixed inset-0 z-50 bg-[var(--surface-overlay)] backdrop-blur-[2px] flex items-center justify-center p-4"
    >
      <div
        role="dialog"
        aria-modal="true"
        :class="maxWidth"
        class="w-full surface-dialog p-5 space-y-4 max-h-[88vh] flex flex-col"
      >
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--border-subtle)] shrink-0">
          <div class="min-w-0">
            <h2 class="text-sm font-semibold text-[var(--ink-primary)] truncate">{{ title }}</h2>
            <p v-if="subtitle" class="text-[11px] text-[var(--ink-muted)] mt-0.5">{{ subtitle }}</p>
          </div>
          <button type="button" @click="emit('close')" aria-label="关闭弹窗" class="btn-ghost p-1 cursor-pointer shrink-0">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="flex-1 min-h-0 overflow-y-auto flex flex-col gap-3">
          <slot />
        </div>

        <div v-if="$slots.footer" class="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-[var(--border-subtle)] shrink-0">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>
