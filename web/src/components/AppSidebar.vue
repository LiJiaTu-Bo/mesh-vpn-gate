<script setup lang="ts">
import BrandLogo from './BrandLogo.vue'
import type { ConsoleTab, User } from '../types'
import { userInitial } from '../utils/format'

defineProps<{
  activeTab: ConsoleTab
  mobileOpen: boolean
  user: User
  vpnCount: number
  userCount: number
  auditCount: number
  onlineCount?: number
  healthStatus?: 'checking' | 'ok' | 'error'
}>()

const emit = defineEmits<{
  'update:activeTab': [tab: ConsoleTab]
  'close-mobile': []
  refresh: []
  logout: []
}>()

function select(tab: ConsoleTab) {
  emit('update:activeTab', tab)
  emit('close-mobile')
}
</script>

<template>
  <div
    v-if="mobileOpen"
    @click="emit('close-mobile')"
    class="fixed inset-0 bg-[var(--surface-overlay)] z-40 lg:hidden"
  ></div>

  <aside
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
    class="fixed lg:sticky top-0 left-0 z-50 lg:z-30 w-[232px] shrink-0 surface-sidebar flex flex-col justify-between p-3.5 h-screen transition-transform duration-200"
  >
    <div class="space-y-6">
      <div class="flex items-center justify-between px-2 pt-1">
        <div class="flex items-center gap-2.5 min-w-0">
          <BrandLogo :size="30" />
          <div class="min-w-0">
            <div class="font-mono-code font-semibold text-[13.5px] text-[var(--ink-primary)] truncate">MeshGate</div>
            <div class="text-[11px] text-[var(--ink-subtle)] truncate">管理控制台</div>
          </div>
        </div>
        <button
          @click="emit('close-mobile')"
          aria-label="关闭导航菜单"
          class="lg:hidden btn-ghost p-1 cursor-pointer"
        >
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <nav aria-label="主导航" class="space-y-1">
        <div class="px-3 pb-1 text-[10.5px] font-semibold tracking-[0.08em] text-[var(--ink-subtle)]">控制平面</div>

        <button
          @click="select('overview')"
          :class="activeTab === 'overview' ? 'nav-item-active' : 'nav-item'"
          class="w-full h-[36px] px-3 text-[12.5px] font-medium flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <rect x="3" y="3" width="7" height="7" rx="1.5" />
              <rect x="14" y="3" width="7" height="7" rx="1.5" />
              <rect x="3" y="14" width="7" height="7" rx="1.5" />
              <rect x="14" y="14" width="7" height="7" rx="1.5" />
            </svg>
            <span>运行总览</span>
          </span>
          <span
            v-if="typeof onlineCount === 'number' && onlineCount > 0"
            class="font-mono-code text-[10.5px] px-1.5 py-0.5 rounded bg-[var(--intent-success-soft)] text-[var(--intent-success-text)]"
          >
            {{ onlineCount }}
          </span>
        </button>

        <button
          @click="select('vpns')"
          :class="activeTab === 'vpns' ? 'nav-item-active' : 'nav-item'"
          class="w-full h-[36px] px-3 text-[12.5px] font-medium flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <rect x="3" y="4" width="18" height="6" rx="1.5" />
              <rect x="3" y="14" width="18" height="6" rx="1.5" />
              <path stroke-linecap="round" d="M7 7h.01M7 17h.01" />
            </svg>
            <span>VPN 节点</span>
          </span>
          <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ vpnCount }}</span>
        </button>

        <button
          @click="select('users')"
          :class="activeTab === 'users' ? 'nav-item-active' : 'nav-item'"
          class="w-full h-[36px] px-3 text-[12.5px] font-medium flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M16 19v-1a4 4 0 00-4-4H7a4 4 0 00-4 4v1" />
              <circle cx="9.5" cy="7.5" r="3" />
              <path stroke-linecap="round" stroke-linejoin="round" d="M21 19v-1a3.5 3.5 0 00-2.5-3.35M16 4.65a3 3 0 010 5.7" />
            </svg>
            <span>成员权限</span>
          </span>
          <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ userCount }}</span>
        </button>

        <button
          @click="select('audits')"
          :class="activeTab === 'audits' ? 'nav-item-active' : 'nav-item'"
          class="w-full h-[36px] px-3 text-[12.5px] font-medium flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6M9 16h6M7 4h10a2 2 0 012 2v14l-3-2-3 2-3-2-3 2V6a2 2 0 012-2z" />
            </svg>
            <span>审计日志</span>
          </span>
          <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ auditCount }}</span>
        </button>
      </nav>
    </div>

    <div class="space-y-3">
      <div class="px-3 py-2.5 rounded-[10px] bg-[var(--surface-panel)] border border-[var(--border-subtle)] space-y-1">
        <div class="flex items-center justify-between gap-2">
          <span class="inline-flex items-center gap-1.5 text-[11px] font-medium text-[var(--ink-primary)]">
            <span
              :class="healthStatus === 'error' ? 'bg-[var(--intent-danger)]' : 'status-dot-live'"
              class="w-1.5 h-1.5 rounded-full shrink-0"
            ></span>
            <span class="font-mono-code">Gateway :10800</span>
          </span>
          <span
            :class="
              healthStatus === 'error'
                ? 'bg-[var(--intent-danger-soft)] border-[var(--intent-danger-border)] text-[var(--intent-danger-text)]'
                : 'bg-[var(--intent-success-soft)] border-[var(--intent-success-border)] text-[var(--intent-success-text)]'
            "
            class="px-1.5 py-0.5 rounded border text-[9.5px] font-mono-code font-semibold"
          >
            {{ healthStatus === 'error' ? 'DOWN' : 'LIVE' }}
          </span>
        </div>
        <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">HTTP CONNECT / SOCKS5</div>
      </div>

      <div class="pt-3 border-t border-[var(--border-subtle)] space-y-2.5">
        <div class="flex items-center gap-2.5 px-1.5">
          <div class="w-8 h-8 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] flex items-center justify-center font-semibold text-xs shrink-0">
            {{ userInitial(user) }}
          </div>
          <div class="min-w-0">
            <div class="text-xs font-semibold text-[var(--ink-primary)] truncate">{{ user.display_name || user.username }}</div>
            <div class="text-[11px] font-mono-code text-[var(--ink-subtle)] truncate">{{ user.username }}</div>
          </div>
        </div>
        <button @click="emit('logout')" class="w-full btn-danger py-1.5 text-xs font-medium cursor-pointer">退出登录</button>
      </div>
    </div>
  </aside>
</template>
