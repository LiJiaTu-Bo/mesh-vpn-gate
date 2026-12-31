<script setup lang="ts">
import BaseModal from '../BaseModal.vue'

defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <BaseModal
    :open="open"
    title="接入引导"
    subtitle="两种接入方式，按你的使用习惯选择，退出客户端都会自动恢复系统网络"
    max-width="max-w-xl"
    @close="emit('close')"
  >
    <div class="space-y-3 text-xs leading-relaxed">
      <!-- 方案 1：推荐 -->
      <div class="p-4 rounded-xl bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] flex items-center justify-between gap-4">
        <div class="space-y-2 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="w-5 h-5 rounded-full bg-[var(--intent-primary)] text-white text-[11px] font-mono-code font-bold flex items-center justify-center shrink-0">1</span>
            <strong class="text-[13px] text-[var(--ink-primary)]">平时开着 Clash（推荐）</strong>
            <span class="px-2 py-0.5 rounded-full bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[var(--intent-success-text)] text-[10px] font-semibold">
              无侵入共存
            </span>
          </div>
          <p class="text-[var(--ink-secondary)]">
            选择「外部 Clash」→「一键导入 Clash」直接唤起客户端添加订阅；或打开「配置与脚本」写入 Clash Verge 全局扩展脚本，与原有机场无缝共存。
          </p>
          <div class="flex flex-wrap gap-1.5 pt-0.5">
            <span class="rule-chip rule-chip-cidr">外部 Clash</span>
            <span class="rule-chip rule-chip-cidr">一键导入订阅</span>
            <span class="rule-chip rule-chip-domain">Verge 扩展脚本</span>
          </div>
        </div>
        <svg class="w-16 h-16 shrink-0 text-[var(--intent-primary-text)] hidden sm:block" fill="none" viewBox="0 0 64 64" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
          <rect x="8" y="14" width="34" height="26" rx="4" />
          <path d="M8 22h34" />
          <circle cx="14" cy="18" r="1.3" fill="currentColor" stroke="none" />
          <circle cx="19" cy="18" r="1.3" fill="currentColor" stroke="none" />
          <path stroke-linejoin="round" d="M46 28l9 3.5v6.5c0 5.5-3.8 9.6-9 11.5-5.2-1.9-9-6-9-11.5v-6.5L46 28z" fill="var(--surface-panel)" />
          <path stroke-linecap="round" stroke-linejoin="round" d="M42.5 38.5l2.5 2.5 4.8-5" />
        </svg>
      </div>

      <!-- 方案 2 -->
      <div class="p-4 rounded-xl bg-[var(--surface-subtle)] border border-[var(--border-subtle)] flex items-center justify-between gap-4">
        <div class="space-y-2 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="w-5 h-5 rounded-full bg-[var(--border-strong)] text-[var(--ink-primary)] text-[11px] font-mono-code font-bold flex items-center justify-center shrink-0">2</span>
            <strong class="text-[13px] text-[var(--ink-primary)]">未安装 Clash</strong>
          </div>
          <p class="text-[var(--ink-muted)]">
            切换为「内置 sing-box」，选择「Proxy 系统代理」或「TUN 虚拟网卡」后点击「启动连接」，退出软件时会自动恢复系统网络。
          </p>
          <div class="flex flex-wrap gap-1.5 pt-0.5">
            <span class="rule-chip">内置 sing-box</span>
            <span class="rule-chip">Proxy / TUN</span>
            <span class="rule-chip">退出自动恢复</span>
          </div>
        </div>
        <svg class="w-16 h-16 shrink-0 text-[var(--ink-muted)] hidden sm:block" fill="none" viewBox="0 0 64 64" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
          <path stroke-linejoin="round" d="M32 10l16 6.5v11.5c0 10.5-6.8 18.2-16 22-9.2-3.8-16-11.5-16-22V16.5L32 10z" />
          <path stroke-linecap="round" d="M32 22v8" />
          <path stroke-linecap="round" d="M26.5 25.5a8 8 0 1011 0" />
        </svg>
      </div>
    </div>

    <template #footer>
      <span class="text-[11px] text-[var(--ink-subtle)] mr-auto">遇到问题请联系企业 IT 管理员</span>
      <button @click="emit('close')" class="btn-brand px-4 py-1.5 text-xs font-semibold cursor-pointer">知道了</button>
    </template>
  </BaseModal>
</template>
