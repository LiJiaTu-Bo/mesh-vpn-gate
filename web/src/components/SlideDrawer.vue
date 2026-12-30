<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'

const props = defineProps<{
  open: boolean
  title: string
  subtitle?: string
}>()

const emit = defineEmits<{ close: [] }>()

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      window.addEventListener('keydown', onKeydown)
    } else {
      window.removeEventListener('keydown', onKeydown)
    }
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
      class="fixed inset-0 z-50 bg-[var(--surface-overlay)] backdrop-blur-[2px] flex justify-end"
    >
      <aside
        role="dialog"
        aria-modal="true"
        class="w-full max-w-[var(--drawer-width)] h-full surface-drawer flex flex-col"
      >
        <div class="px-6 py-4 flex items-start justify-between gap-3 border-b border-[var(--border-subtle)] shrink-0">
          <div class="min-w-0">
            <h2 class="text-[15px] font-semibold text-[var(--ink-primary)] truncate">{{ title }}</h2>
            <p v-if="subtitle" class="text-xs text-[var(--ink-muted)] mt-0.5 truncate">{{ subtitle }}</p>
          </div>
          <button
            type="button"
            @click="emit('close')"
            aria-label="关闭抽屉"
            class="btn-ghost p-1.5 cursor-pointer shrink-0"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="flex-1 min-h-0 overflow-y-auto px-6 py-5 space-y-5">
          <slot />
        </div>

        <div v-if="$slots.footer" class="px-6 py-3.5 border-t border-[var(--border-subtle)] flex items-center justify-between gap-2 shrink-0 bg-[var(--surface-subtle)]/50">
          <slot name="footer" />
        </div>
      </aside>
    </div>
  </Teleport>
</template>
