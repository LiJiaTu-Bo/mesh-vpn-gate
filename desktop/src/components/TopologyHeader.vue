<script setup lang="ts">
import type { DesktopView, SavedGateway, SessionState, ThemeMode } from '../types'

defineProps<{
  activeView: DesktopView
  session: SessionState
  serverHost: string
  savedGateways: SavedGateway[]
  theme: ThemeMode
  connected: boolean
  onlineCount: number
  totalCount: number
}>()

const emit = defineEmits<{
  'switch-gateway': [url: string]
  refresh: []
  'toggle-theme': []
  logout: []
}>()
</script>

<template>
  <header class="sticky top-0 z-20 bg-[var(--surface-panel)]/90 backdrop-blur border-b border-[var(--border-subtle)] px-5 h-[56px] flex items-center justify-between gap-4">
    <div class="min-w-0 flex items-center gap-3 flex-wrap">
      <h1 class="text-[15px] font-semibold text-[var(--ink-primary)] shrink-0">
        {{ activeView === 'overview' ? '连接总览' : '网络接入' }}
      </h1>

      <div class="hidden sm:flex items-center gap-2 min-w-0">
        <span class="text-[var(--border-strong)]">|</span>
        <span class="font-mono-code text-[11.5px] text-[var(--ink-muted)] truncate">
          网关 {{ serverHost }}:10800
        </span>

        <select
          v-if="savedGateways.length > 1"
          :value="session.serverUrl"
          aria-label="切换网关"
          @change="(e) => emit('switch-gateway', (e.target as HTMLSelectElement).value)"
          class="field-control h-[26px] px-2 text-[11px] font-mono-code cursor-pointer"
        >
          <option v-for="gw in savedGateways" :key="gw.url" :value="gw.url">
            {{ gw.name }} ({{ gw.url.replace(/^https?:\/\//, '') }})
          </option>
        </select>

        <span class="text-[10.5px] font-mono-code text-[var(--ink-subtle)] hidden lg:inline">
          · 同步 {{ session.syncedAt }}
        </span>
      </div>
    </div>

    <div class="flex items-center gap-2 shrink-0">
      <span
        :class="
          connected
            ? 'bg-[var(--intent-success-soft)] border-[var(--intent-success-border)] text-[var(--intent-success-text)]'
            : 'bg-[var(--surface-subtle)] border-[var(--border-default)] text-[var(--ink-secondary)]'
        "
        class="inline-flex items-center gap-1.5 px-2.5 h-[28px] rounded-full border font-mono-code text-[11px] font-semibold"
      >
        <span
          :class="connected || onlineCount > 0 ? 'status-dot-live' : 'bg-[var(--ink-subtle)]'"
          class="w-1.5 h-1.5 rounded-full"
        ></span>
        <span>{{ onlineCount }}/{{ totalCount }} 在线</span>
      </span>

      <button
        @click="emit('refresh')"
        aria-label="刷新节点"
        title="刷新节点"
        class="btn-ghost w-[30px] h-[30px] flex items-center justify-center cursor-pointer"
      >
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5M5.6 15a8 8 0 0013.4 2.4L20 15M4 9l1-2.4A8 8 0 0118.4 9" />
        </svg>
      </button>

      <button
        @click="emit('toggle-theme')"
        :aria-label="theme === 'dark' ? '切换浅色模式' : '切换深色模式'"
        class="btn-ghost w-[30px] h-[30px] flex items-center justify-center cursor-pointer"
      >
        <svg v-if="theme === 'dark'" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <circle cx="12" cy="12" r="4" />
          <path stroke-linecap="round" d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
        </svg>
        <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
        </svg>
      </button>
    </div>
  </header>
</template>
