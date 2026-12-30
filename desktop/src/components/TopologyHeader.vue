<script setup lang="ts">
import type { AccessMethod, SessionState, ThemeMode } from '../types'

defineProps<{
  session: SessionState
  serverHost: string
  theme: ThemeMode
  connected: boolean
  accessMethod: AccessMethod
  localPort: number
  onlineCount: number
  totalCount: number
}>()

const emit = defineEmits<{
  refresh: []
  'toggle-theme': []
  logout: []
}>()
</script>

<template>
  <header class="bg-[var(--surface-panel)] border-b border-[var(--border-subtle)] px-6 py-3.5 space-y-3">
    <div class="flex items-start justify-between gap-4">
      <div class="min-w-0">
        <div class="flex items-center gap-2.5 flex-wrap">
          <h1 class="text-sm font-semibold text-[var(--ink-primary)]">公司 VPN 网关</h1>
          <span class="font-mono-code text-[11px] text-[var(--ink-subtle)] truncate">{{ session.serverUrl }}</span>
        </div>
        <div class="text-[11px] text-[var(--ink-subtle)] mt-0.5">上次同步 {{ session.syncedAt }}</div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button @click="emit('refresh')" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">刷新</button>
        <button @click="emit('toggle-theme')" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">
          {{ theme === 'light' ? '深色' : '浅色' }}
        </button>
        <button @click="emit('logout')" class="btn-danger px-2.5 py-1 text-xs cursor-pointer">退出</button>
      </div>
    </div>

    <div class="grid grid-cols-[auto_1fr_auto_1fr_auto] items-center gap-2.5">
      <div class="px-3 py-1.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-medium text-[var(--ink-primary)]">本机终端</div>
        <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">
          {{ connected ? `127.0.0.1:${localPort}` : accessMethod === 'clash' ? 'Clash TUN' : '待接管' }}
        </div>
      </div>

      <div :class="connected ? 'topo-track-active' : accessMethod === 'clash' ? 'topo-track-clash' : 'topo-track'"></div>

      <div class="px-3 py-1.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-medium text-[var(--ink-primary)]">统一网关</div>
        <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">{{ serverHost }}:10800</div>
      </div>

      <div :class="connected ? 'topo-track-active' : onlineCount > 0 ? 'topo-track-clash' : 'topo-track'"></div>

      <div class="px-3 py-1.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-medium text-[var(--ink-primary)]">项目节点</div>
        <div class="text-[10.5px] font-mono-code text-[var(--intent-success-text)]">{{ onlineCount }} / {{ totalCount }} 在线</div>
      </div>
    </div>
  </header>
</template>
