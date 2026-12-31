<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    variant?: 'success' | 'danger' | 'warning' | 'neutral' | 'info'
    label: string
    live?: boolean
  }>(),
  { variant: 'neutral', live: false }
)

const toneMap: Record<string, string> = {
  success: 'bg-[var(--intent-success-soft)] text-[var(--intent-success-text)] border-[var(--intent-success-border)]',
  danger: 'bg-[var(--intent-danger-soft)] text-[var(--intent-danger-text)] border-[var(--intent-danger-border)]',
  warning: 'bg-[var(--intent-warning-soft)] text-[var(--intent-warning-text)] border-[var(--intent-warning-border)]',
  info: 'bg-[var(--intent-primary-soft)] text-[var(--intent-primary-text)] border-[var(--intent-primary-border)]',
  neutral: 'bg-[var(--surface-subtle)] text-[var(--ink-muted)] border-[var(--border-default)]',
}

const dotMap: Record<string, string> = {
  success: 'bg-[var(--intent-success)]',
  danger: 'bg-[var(--intent-danger)]',
  warning: 'bg-[var(--intent-warning)]',
  info: 'bg-[var(--intent-primary)]',
  neutral: 'bg-[var(--ink-subtle)]',
}
</script>

<template>
  <span
    :class="toneMap[props.variant]"
    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full border text-[11px] font-semibold whitespace-nowrap"
  >
    <span
      :class="props.live && props.variant === 'success' ? 'status-dot-live' : dotMap[props.variant]"
      class="w-1.5 h-1.5 rounded-full shrink-0"
    ></span>
    <span>{{ label }}</span>
  </span>
</template>
