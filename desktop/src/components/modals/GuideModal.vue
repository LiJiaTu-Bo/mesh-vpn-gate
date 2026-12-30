<script setup lang="ts">
import BaseModal from '../BaseModal.vue'

defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <BaseModal :open="open" title="接入引导" max-width="max-w-md" @close="emit('close')">
    <div class="space-y-3 text-xs text-[var(--ink-muted)] leading-relaxed">
      <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)]">
        <strong class="block text-[var(--ink-primary)] mb-1">1. 平时开着 Clash（推荐）</strong>
        选择「外部 Clash」，点击「一键导入 Clash」直接唤起客户端添加订阅；或打开「配置与脚本」写入 Clash Verge 全局扩展脚本，与原有机场无缝共存。
      </div>
      <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)]">
        <strong class="block text-[var(--ink-primary)] mb-1">2. 未安装 Clash</strong>
        切换为「内置 sing-box」，选择「系统代理」或「TUN 网卡」后点击「连接内核」，退出软件时会自动恢复系统网络。
      </div>
    </div>
    <template #footer>
      <div></div>
      <button @click="emit('close')" class="btn-primary px-4 py-1.5 text-xs font-medium cursor-pointer">知道了</button>
    </template>
  </BaseModal>
</template>
