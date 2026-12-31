<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppSidebar from './components/AppSidebar.vue'
import MetricsStrip from './components/MetricsStrip.vue'
import CreateVpnModal from './components/modals/CreateVpnModal.vue'
import CreateUserModal from './components/modals/CreateUserModal.vue'
import PermissionModal from './components/modals/PermissionModal.vue'
import NodeDetailDrawer from './components/modals/NodeDetailDrawer.vue'
import LoginView from './views/LoginView.vue'
import DashboardView from './views/DashboardView.vue'
import VpnNodesView from './views/VpnNodesView.vue'
import UsersView from './views/UsersView.vue'
import AuditsView from './views/AuditsView.vue'
import { useTheme } from './composables/useTheme'
import { useToast } from './composables/useToast'
import { useConsoleStore } from './composables/useConsoleStore'
import { userInitial } from './utils/format'
import type { ConsoleTab, CreateUserPayload, CreateVpnPayload, User, VPNNode } from './types'

const { theme, toggleTheme, initTheme } = useTheme()
const { toastMsg, errorMsg, notify, setError, clearError, copyText } = useToast()
const store = useConsoleStore({ notify, setError, clearError })

const activeTab = ref<ConsoleTab>('overview')
const mobileNavOpen = ref(false)
const showCreateVPN = ref(false)
const showCreateUser = ref(false)
const permModalUser = ref<User | null>(null)
const activeDrawerNodeId = ref<number | null>(null)
const globalSearch = ref('')
const routedSearchQuery = ref('')

const activeDrawerNode = computed<VPNNode | null>(() => {
  if (!activeDrawerNodeId.value) return null
  return store.vpns.value.find((v) => v.id === activeDrawerNodeId.value) || null
})

const pageTitle = computed(() => {
  if (activeTab.value === 'overview') return '运行总览'
  if (activeTab.value === 'vpns') return 'VPN 节点'
  if (activeTab.value === 'users') return '成员权限'
  return '审计日志'
})

function handleGlobalSearch() {
  const q = globalSearch.value.trim()
  if (!q) return
  routedSearchQuery.value = q
  if (activeTab.value === 'overview') {
    activeTab.value = 'vpns'
  }
}

function handleSelectNode(node: VPNNode) {
  activeDrawerNodeId.value = node.id
}

async function handleCreateVPN(payload: CreateVpnPayload) {
  try {
    await store.createVPN(payload)
    showCreateVPN.value = false
  } catch (err: any) {
    setError(err.message || '创建节点失败')
  }
}

async function handleCreateUser(payload: CreateUserPayload) {
  try {
    await store.createUser(payload)
    showCreateUser.value = false
  } catch (err: any) {
    setError(err.message || '创建成员失败')
  }
}

async function handleSavePermissions(user: User, nodeIds: number[]) {
  try {
    await store.savePermissions(user, nodeIds)
    permModalUser.value = null
  } catch (err: any) {
    setError(err.message || '保存授权失败')
  }
}

async function handleDeleteNode(node: VPNNode) {
  const deleted = await store.deleteVPN(node)
  if (deleted && activeDrawerNodeId.value === node.id) {
    activeDrawerNodeId.value = null
  }
}

onMounted(async () => {
  initTheme()
  store.probeHealth()
  await store.restoreSession()
})
</script>

<template>
  <LoginView
    v-if="!store.currentUser.value"
    :theme="theme"
    :health-status="store.healthStatus.value"
    :on-submit-login="store.login"
    @toggle-theme="toggleTheme"
  />

  <div v-else class="min-h-screen flex bg-[var(--surface-canvas)]">
    <AppSidebar
      v-model:active-tab="activeTab"
      :mobile-open="mobileNavOpen"
      :user="store.currentUser.value"
      :vpn-count="store.vpns.value.length"
      :user-count="store.users.value.length"
      :audit-count="store.audits.value.length"
      :online-count="store.onlineVPNCount.value"
      :health-status="store.healthStatus.value"
      @close-mobile="mobileNavOpen = false"
      @refresh="store.refreshAll"
      @logout="store.logout"
    />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="sticky top-0 z-30 surface-header px-5 lg:px-7 h-[56px] flex items-center">
        <div class="w-full max-w-[1440px] mx-auto flex items-center justify-between gap-4">
          <div class="flex items-center gap-3 min-w-0">
            <button @click="mobileNavOpen = true" aria-label="打开导航菜单" class="lg:hidden btn-ghost p-1.5 cursor-pointer">
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16" />
              </svg>
            </button>
            <div class="min-w-0 flex items-center gap-2">
              <span class="hidden sm:inline text-xs text-[var(--ink-subtle)]">控制台 /</span>
              <h1 class="text-[15px] font-semibold text-[var(--ink-primary)] truncate">{{ pageTitle }}</h1>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <form @submit.prevent="handleGlobalSearch" class="hidden md:block relative">
              <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <circle cx="11" cy="11" r="7" />
                <path stroke-linecap="round" d="M20 20l-3.5-3.5" />
              </svg>
              <input
                v-model="globalSearch"
                type="search"
                aria-label="全局搜索"
                placeholder="搜索节点、代号或成员…"
                class="field-control w-[220px] xl:w-[280px] h-[32px] pl-8 pr-3 text-xs"
              />
            </form>

            <button
              @click="store.refreshAll"
              :title="store.loading.value ? '正在刷新' : '刷新数据'"
              aria-label="刷新数据"
              class="btn-ghost h-[32px] px-2.5 text-xs flex items-center gap-1.5 cursor-pointer"
            >
              <svg :class="store.loading.value ? 'animate-spin' : ''" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5M5.6 15a8 8 0 0013.4 2.4L20 15M4 9l1-2.4A8 8 0 0118.4 9" />
              </svg>
              <span class="hidden sm:inline">{{ store.loading.value ? '刷新中' : '刷新' }}</span>
            </button>

            <button
              @click="toggleTheme"
              :aria-label="theme === 'dark' ? '切换浅色模式' : '切换深色模式'"
              class="btn-ghost w-[32px] h-[32px] flex items-center justify-center cursor-pointer"
            >
              <svg v-if="theme === 'dark'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <circle cx="12" cy="12" r="4" />
                <path stroke-linecap="round" d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
              </svg>
              <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
              </svg>
            </button>

            <div class="hidden sm:flex w-8 h-8 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] items-center justify-center font-semibold text-xs">
              {{ userInitial(store.currentUser.value) }}
            </div>
          </div>
        </div>
      </header>

      <main class="flex-1 px-5 lg:px-7 py-5">
        <div class="max-w-[1440px] mx-auto space-y-4">
          <div
            v-if="toastMsg"
            role="status"
            class="px-3.5 py-2.5 rounded-lg bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[var(--intent-success-text)] text-xs font-medium"
          >
            {{ toastMsg }}
          </div>
          <div
            v-if="errorMsg"
            role="alert"
            class="px-3.5 py-2.5 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs flex items-center justify-between gap-3"
          >
            <span>{{ errorMsg }}</span>
            <button @click="clearError" class="underline shrink-0 cursor-pointer">关闭</button>
          </div>
          <div
            v-if="store.createdAgentToken.value"
            class="p-3.5 rounded-lg bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-[var(--intent-warning-text)] text-xs space-y-2"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold">外置 Agent Token（仅显示一次，请立即保存）</span>
              <button @click="store.createdAgentToken.value = ''" class="underline cursor-pointer">我已保存</button>
            </div>
            <div class="flex items-center gap-2">
              <code class="flex-1 px-3 py-1.5 rounded bg-[var(--surface-panel)] border border-[var(--border-default)] font-mono-code select-all truncate">
                {{ store.createdAgentToken.value }}
              </code>
              <button @click="copyText(store.createdAgentToken.value, '已复制 Agent Token')" class="btn-primary px-3 py-1.5 text-xs shrink-0 cursor-pointer">
                复制
              </button>
            </div>
          </div>

          <MetricsStrip
            v-if="activeTab !== 'overview'"
            :online-v-p-n-count="store.onlineVPNCount.value"
            :total-v-p-n-count="store.vpns.value.length"
            :active-user-count="store.activeUserCount.value"
            :total-user-count="store.users.value.length"
            :dial-event-count="store.dialEventCount.value"
            :total-traffic-bytes="store.totalTrafficBytes.value"
          />

          <DashboardView
            v-if="activeTab === 'overview'"
            :vpns="store.vpns.value"
            :audits="store.audits.value"
            :online-v-p-n-count="store.onlineVPNCount.value"
            :total-v-p-n-count="store.vpns.value.length"
            :active-user-count="store.activeUserCount.value"
            :total-user-count="store.users.value.length"
            :dial-event-count="store.dialEventCount.value"
            :total-traffic-bytes="store.totalTrafficBytes.value"
            @navigate="(t) => (activeTab = t)"
            @select-node="handleSelectNode"
          />

          <VpnNodesView
            v-else-if="activeTab === 'vpns'"
            :vpns="store.vpns.value"
            :audits="store.audits.value"
            :selected-node-id="activeDrawerNodeId"
            :initial-search="routedSearchQuery"
            @create="showCreateVPN = true"
            @select="(n) => (activeDrawerNodeId = n.id)"
            @toggle="store.toggleVPN"
            @copy="copyText"
          />

          <UsersView
            v-else-if="activeTab === 'users'"
            :users="store.users.value"
            :vpns="store.vpns.value"
            :current-user-id="store.currentUser.value?.id"
            :initial-search="routedSearchQuery"
            @create="showCreateUser = true"
            @assign-perm="(u) => (permModalUser = u)"
            @save-perm="handleSavePermissions"
            @toggle-status="store.toggleUserStatus"
          />

          <AuditsView v-else :audits="store.audits.value" :initial-search="routedSearchQuery" />
        </div>
      </main>
    </div>

    <CreateVpnModal :open="showCreateVPN" @close="showCreateVPN = false" @submit="handleCreateVPN" />
    <CreateUserModal :open="showCreateUser" @close="showCreateUser = false" @submit="handleCreateUser" />
    <PermissionModal :user="permModalUser" :vpns="store.vpns.value" @close="permModalUser = null" @save="handleSavePermissions" />
    <NodeDetailDrawer
      :node="activeDrawerNode"
      :fetch-logs="store.fetchVPNLogs"
      @close="activeDrawerNodeId = null"
      @toggle="store.toggleVPN"
      @remove="handleDeleteNode"
      @copy="copyText"
    />
  </div>
</template>
