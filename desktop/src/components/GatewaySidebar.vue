<script setup lang="ts">
import BrandLogo from './BrandLogo.vue'
import StatusBadge from './StatusBadge.vue'
import type { AccessMethod, DesktopView, SavedGateway, SessionState, TunnelMode } from '../types'

defineProps<{
  activeView: DesktopView
  session: SessionState
  savedGateways: SavedGateway[]
  accessMethod: AccessMethod
  tunnelMode: TunnelMode
  localPort: number
  connected: boolean
  busy: boolean
  selectedCount: number
  onlineCount: number
  vpnCount: number
}>()

const emit = defineEmits<{
  'update:activeView': [view: DesktopView]
  'toggle-connect': []
  'switch-gateway': [url: string]
  refresh: []
  logout: []
}>()
</script>

<template>
  <aside class="w-[244px] shrink-0 surface-sidebar p-3.5 flex flex-col justify-between gap-4 sticky top-0 h-screen">
    <div class="space-y-4">
      <div class="flex items-center gap-2.5 px-1.5 pt-1">
        <BrandLogo :size="28" />
        <div class="min-w-0">
          <div class="font-mono-code font-semibold text-[13px] text-[var(--ink-primary)] truncate">MeshGate</div>
          <div class="text-[10.5px] text-[var(--ink-subtle)] truncate">桌面客户端</div>
        </div>
      </div>

      <div class="panel p-3.5 space-y-3">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-semibold text-[var(--ink-primary)]">连接状态</span>
          <StatusBadge
            :variant="connected ? 'success' : accessMethod === 'clash' ? 'info' : 'neutral'"
            :label="connected ? '已连接' : accessMethod === 'clash' ? 'Clash 共存' : '待连接'"
            :live="connected"
          />
        </div>

        <div class="space-y-0.5 text-[11px]">
          <div class="font-mono-code text-[var(--ink-primary)] truncate">
            {{ connected ? `sing-box · ${tunnelMode === 'tun' ? 'TUN' : `:${localPort}`}` : session.displayName }}
          </div>
          <div class="text-[var(--ink-subtle)]">
            已选 {{ selectedCount }} / 在线 {{ onlineCount }} 个节点
          </div>
        </div>

        <button
          @click="emit('toggle-connect')"
          :disabled="busy"
          :class="connected ? 'btn-danger' : 'btn-primary'"
          class="w-full py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '处理中...' : connected ? '断开内核' : '连接内核' }}
        </button>
      </div>

      <div class="space-y-1.5">
        <div class="flex items-center justify-between px-1.5 text-[11px] text-[var(--ink-subtle)]">
          <span>已保存网关 ({{ savedGateways.length || 1 }})</span>
          <div class="flex items-center gap-2">
            <button @click="emit('refresh')" class="hover:text-[var(--ink-primary)] cursor-pointer">刷新</button>
            <button @click="emit('logout')" class="hover:text-[var(--ink-primary)] cursor-pointer">切换</button>
          </div>
        </div>

        <div class="space-y-1">
          <button
            v-for="gw in savedGateways"
            :key="gw.url"
            @click="emit('switch-gateway', gw.url)"
            :class="
              gw.url === session.serverUrl
                ? 'bg-[var(--surface-panel)] border-[var(--intent-primary-border)]'
                : 'border-transparent hover:bg-[var(--surface-hover)]'
            "
            class="w-full text-left p-2 rounded-lg border flex items-center gap-2 cursor-pointer transition-colors"
          >
            <span
              v-if="gw.url === session.serverUrl"
              :class="connected ? 'bg-[var(--intent-success)]' : 'bg-[var(--intent-primary)]'"
              class="w-1 h-6 rounded-full shrink-0"
            ></span>
            <div class="min-w-0 flex-1">
              <div class="text-xs font-medium text-[var(--ink-primary)] truncate">{{ gw.name }}</div>
              <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)] truncate">
                {{ gw.url.replace(/^https?:\/\//, '') }}
              </div>
            </div>
          </button>
        </div>
      </div>
    </div>

    <nav aria-label="工作台视图" class="pt-3 border-t border-[var(--border-subtle)] space-y-0.5">
      <button
        @click="emit('update:activeView', 'overview')"
        :class="activeView === 'overview' ? 'nav-item-active' : 'nav-item'"
        class="w-full px-3 py-2 text-xs flex items-center justify-between cursor-pointer"
      >
        <span class="flex items-center gap-2">
          <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="6" cy="12" r="2.5" />
            <circle cx="18" cy="6" r="2.5" />
            <circle cx="18" cy="18" r="2.5" />
            <path stroke-linecap="round" d="M8.3 10.8L15.7 7.2M8.3 13.2L15.7 16.8" />
          </svg>
          <span>环境总览</span>
        </span>
        <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ vpnCount }}</span>
      </button>

      <button
        @click="emit('update:activeView', 'access')"
        :class="activeView === 'access' ? 'nav-item-active' : 'nav-item'"
        class="w-full px-3 py-2 text-xs flex items-center justify-between cursor-pointer"
      >
        <span class="flex items-center gap-2">
          <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 007.54.54l2-2a5 5 0 00-7.07-7.07l-1.72 1.71" />
            <path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 00-7.54-.54l-2 2a5 5 0 007.07 7.07l1.71-1.71" />
          </svg>
          <span>网络接入</span>
        </span>
        <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ selectedCount }}</span>
      </button>
    </nav>
  </aside>
</template>
