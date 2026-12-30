<script setup lang="ts">
import { formatBytes } from '../utils/format'

defineProps<{
  onlineVPNCount: number
  totalVPNCount: number
  activeUserCount: number
  totalUserCount: number
  dialEventCount: number
  totalTrafficBytes: number
}>()
</script>

<template>
  <section aria-label="核心运行指标" class="panel grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x divide-[var(--border-subtle)]">
    <div class="px-4 py-3 flex items-center justify-between gap-2">
      <span class="text-xs text-[var(--ink-muted)]">在线通道</span>
      <span class="font-mono-code text-sm font-semibold">
        <span class="text-[var(--intent-success-text)]">{{ onlineVPNCount }}</span>
        <span class="text-[var(--ink-subtle)] font-normal"> / {{ totalVPNCount }}</span>
      </span>
    </div>
    <div class="px-4 py-3 flex items-center justify-between gap-2">
      <span class="text-xs text-[var(--ink-muted)]">正常成员</span>
      <span class="font-mono-code text-sm font-semibold text-[var(--ink-primary)]">
        {{ activeUserCount }}<span class="text-[var(--ink-subtle)] font-normal"> / {{ totalUserCount }}</span>
      </span>
    </div>
    <div class="px-4 py-3 flex items-center justify-between gap-2">
      <span class="text-xs text-[var(--ink-muted)]">近期转发</span>
      <span class="font-mono-code text-sm font-semibold text-[var(--ink-primary)]">{{ dialEventCount }}</span>
    </div>
    <div class="px-4 py-3 flex items-center justify-between gap-2">
      <span class="text-xs text-[var(--ink-muted)]">累计流量</span>
      <span class="font-mono-code text-sm font-semibold text-[var(--ink-primary)]">{{ formatBytes(totalTrafficBytes) }}</span>
    </div>
  </section>
</template>
