<script setup lang="ts">
import BrandLogo from './BrandLogo.vue'
import type { DesktopView, SessionState } from '../types'

defineProps<{
  activeView: DesktopView
  session: SessionState
  connected: boolean
  selectedCount: number
  onlineCount: number
  vpnCount: number
}>()

const emit = defineEmits<{
  'update:activeView': [view: DesktopView]
  'open-export': []
  'open-guide': []
  logout: []
}>()
</script>

<template>
  <aside
    aria-label="桌面端导航栏"
    class="w-[76px] shrink-0 surface-sidebar py-4 flex flex-col items-center justify-between sticky top-0 h-screen"
  >
    <div class="flex flex-col items-center gap-6 w-full">
      <button
        @click="emit('update:activeView', 'overview')"
        title="MeshGate"
        aria-label="回到连接总览"
        class="p-1.5 rounded-xl hover:bg-[var(--surface-hover)] transition-colors cursor-pointer"
      >
        <BrandLogo :size="34" />
      </button>

      <nav class="flex flex-col items-center gap-2 w-full px-2.5">
        <button
          @click="emit('update:activeView', 'overview')"
          title="连接总览"
          aria-label="连接总览"
          :class="activeView === 'overview' ? 'nav-item-active' : 'nav-item'"
          class="relative w-11 h-11 flex items-center justify-center cursor-pointer"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <rect x="3" y="3" width="7" height="7" rx="1.5" />
            <rect x="14" y="3" width="7" height="7" rx="1.5" />
            <rect x="3" y="14" width="7" height="7" rx="1.5" />
            <rect x="14" y="14" width="7" height="7" rx="1.5" />
          </svg>
          <span
            v-if="onlineCount > 0"
            class="absolute -top-0.5 -right-0.5 min-w-[16px] h-[16px] px-1 rounded-full bg-[var(--intent-success)] text-white text-[9.5px] font-mono-code font-bold flex items-center justify-center"
          >
            {{ onlineCount }}
          </span>
        </button>

        <button
          @click="emit('update:activeView', 'access')"
          title="网络接入与节点选择"
          aria-label="网络接入"
          :class="activeView === 'access' ? 'nav-item-active' : 'nav-item'"
          class="relative w-11 h-11 flex items-center justify-center cursor-pointer"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M8 9l-3 3 3 3M16 9l3 3-3 3M13 6l-2 12" />
          </svg>
          <span
            v-if="selectedCount > 0"
            class="absolute -top-0.5 -right-0.5 min-w-[16px] h-[16px] px-1 rounded-full bg-[var(--intent-primary)] text-white text-[9.5px] font-mono-code font-bold flex items-center justify-center"
          >
            {{ selectedCount }}
          </span>
        </button>

        <button
          @click="emit('open-export')"
          title="导出 Clash 配置与脚本"
          aria-label="配置导出"
          class="nav-item w-11 h-11 flex items-center justify-center cursor-pointer"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3v12m0 0l4-4m-4 4l-4-4M4 19h16" />
          </svg>
        </button>

        <button
          @click="emit('open-guide')"
          title="接入引导"
          aria-label="接入引导"
          class="nav-item w-11 h-11 flex items-center justify-center cursor-pointer"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M4 5a2 2 0 012-2h12v18H6a2 2 0 01-2-2V5z" />
            <path stroke-linecap="round" d="M8 7h6M8 11h6" />
          </svg>
        </button>
      </nav>
    </div>

    <div class="flex flex-col items-center gap-2.5">
      <div class="relative" :title="`${session.displayName || session.username} · ${vpnCount} 个节点`">
        <div class="w-9 h-9 rounded-full bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] flex items-center justify-center font-semibold text-xs">
          {{ (session.displayName || session.username || 'U').slice(0, 1).toUpperCase() }}
        </div>
        <span
          :class="connected ? 'bg-[var(--intent-success)]' : onlineCount > 0 ? 'bg-[var(--intent-primary)]' : 'bg-[var(--ink-subtle)]'"
          class="absolute -right-0.5 -bottom-0.5 w-2.5 h-2.5 rounded-full border-2 border-[var(--surface-sidebar)]"
        ></span>
      </div>

      <button
        @click="emit('logout')"
        title="退出登录"
        aria-label="退出登录"
        class="w-9 h-9 rounded-lg flex items-center justify-center text-[var(--ink-muted)] hover:text-[var(--intent-danger-text)] hover:bg-[var(--intent-danger-soft)] transition-colors cursor-pointer"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M15 4h3a2 2 0 012 2v12a2 2 0 01-2 2h-3M10 17l5-5-5-5M15 12H4" />
        </svg>
      </button>
    </div>
  </aside>
</template>
