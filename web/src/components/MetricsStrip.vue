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
  <section
    aria-label="核心运行指标"
    class="panel grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x divide-[var(--border-subtle)] overflow-hidden"
  >
    <div class="px-4 py-3.5 space-y-1">
      <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-[var(--ink-muted)]">
        <span>在线通道</span>
        <span class="w-2 h-2 rounded-full status-dot-live shrink-0" aria-hidden="true"></span>
      </div>
      <div class="font-mono-code text-lg font-semibold leading-tight tracking-tight">
        <span class="text-[var(--intent-success-text)]">{{ onlineVPNCount }}</span>
        <span class="text-[var(--ink-subtle)] text-sm font-normal"> / {{ totalVPNCount }}</span>
      </div>
      <div class="text-[10.5px] text-[var(--ink-subtle)]">容器与外置 Agent 合计</div>
    </div>

    <div class="px-4 py-3.5 space-y-1">
      <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-[var(--ink-muted)]">
        <span>正常成员</span>
        <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M16 19v-1a4 4 0 00-4-4H7a4 4 0 00-4 4v1" />
          <circle cx="9.5" cy="7.5" r="3" />
        </svg>
      </div>
      <div class="font-mono-code text-lg font-semibold leading-tight tracking-tight text-[var(--ink-primary)]">
        {{ activeUserCount }}<span class="text-[var(--ink-subtle)] text-sm font-normal"> / {{ totalUserCount }}</span>
      </div>
      <div class="text-[10.5px] text-[var(--ink-subtle)]">已启用 RBAC 访问权限</div>
    </div>

    <div class="px-4 py-3.5 space-y-1">
      <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-[var(--ink-muted)]">
        <span>近期转发</span>
        <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M4 12h16m-5-5l5 5-5 5" />
        </svg>
      </div>
      <div class="font-mono-code text-lg font-semibold leading-tight tracking-tight text-[var(--ink-primary)]">
        {{ dialEventCount }}
      </div>
      <div class="text-[10.5px] text-[var(--ink-subtle)]">网关单端口拨号记录</div>
    </div>

    <div class="px-4 py-3.5 space-y-1">
      <div class="flex items-center justify-between gap-2 text-[11px] font-medium text-[var(--ink-muted)]">
        <span>累计流量</span>
        <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M3 15l5-5 4 4 9-9" />
        </svg>
      </div>
      <div class="font-mono-code text-lg font-semibold leading-tight tracking-tight text-[var(--ink-primary)]">
        {{ formatBytes(totalTrafficBytes) }}
      </div>
      <div class="text-[10.5px] text-[var(--ink-subtle)]">上下行隧道字节汇总</div>
    </div>
  </section>
</template>
