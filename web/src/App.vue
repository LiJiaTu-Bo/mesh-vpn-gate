<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppSidebar from './components/AppSidebar.vue'
import MetricsStrip from './components/MetricsStrip.vue'
import CreateVpnModal from './components/modals/CreateVpnModal.vue'
import CreateUserModal from './components/modals/CreateUserModal.vue'
import PermissionModal from './components/modals/PermissionModal.vue'
import NodeDetailDrawer from './components/modals/NodeDetailDrawer.vue'
import LoginView from './views/LoginView.vue'
import VpnNodesView from './views/VpnNodesView.vue'
import UsersView from './views/UsersView.vue'
import AuditsView from './views/AuditsView.vue'
import { useTheme } from './composables/useTheme'
import { useToast } from './composables/useToast'
import { useConsoleStore } from './composables/useConsoleStore'
import type { ConsoleTab, CreateUserPayload, CreateVpnPayload, User, VPNNode } from './types'

const { theme, toggleTheme, initTheme } = useTheme()
const { toastMsg, errorMsg, notify, setError, clearError, copyText } = useToast()
const store = useConsoleStore({ notify, setError, clearError })

const activeTab = ref<ConsoleTab>('vpns')
const mobileNavOpen = ref(false)
const showCreateVPN = ref(false)
const showCreateUser = ref(false)
const permModalUser = ref<User | null>(null)
const activeDrawerNodeId = ref<number | null>(null)

const activeDrawerNode = computed<VPNNode | null>(() => {
  if (!activeDrawerNodeId.value) return null
  return store.vpns.value.find((v) => v.id === activeDrawerNodeId.value) || null
})

const pageTitle = computed(() => {
  if (activeTab.value === 'vpns') return 'VPN 节点'
  if (activeTab.value === 'users') return '成员权限'
  return '审计日志'
})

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
      @close-mobile="mobileNavOpen = false"
      @refresh="store.refreshAll"
      @logout="store.logout"
    />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="sticky top-0 z-30 surface-header px-5 lg:px-7 py-3 flex items-center justify-between gap-4">
        <div class="flex items-center gap-3 min-w-0">
          <button @click="mobileNavOpen = true" aria-label="打开导航菜单" class="lg:hidden btn-ghost p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          </button>
          <h1 class="text-[15px] font-semibold text-[var(--ink-primary)] truncate">{{ pageTitle }}</h1>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <button @click="store.refreshAll" class="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer">
            {{ store.loading.value ? '刷新中...' : '刷新' }}
          </button>
          <button @click="toggleTheme" :aria-label="theme === 'dark' ? '切换浅色' : '切换深色'" class="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer">
            {{ theme === 'dark' ? '浅色' : '深色' }}
          </button>
        </div>
      </header>

      <main class="flex-1 px-5 lg:px-7 py-5">
        <div class="max-w-7xl mx-auto space-y-4">
          <MetricsStrip
            :online-v-p-n-count="store.onlineVPNCount.value"
            :total-v-p-n-count="store.vpns.value.length"
            :active-user-count="store.activeUserCount.value"
            :total-user-count="store.users.value.length"
            :dial-event-count="store.dialEventCount.value"
            :total-traffic-bytes="store.totalTrafficBytes.value"
          />

          <div
            v-if="toastMsg"
            role="status"
            class="px-3.5 py-2 rounded-lg bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[var(--intent-success-text)] text-xs font-medium"
          >
            {{ toastMsg }}
          </div>
          <div
            v-if="errorMsg"
            role="alert"
            class="px-3.5 py-2 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs flex items-center justify-between gap-3"
          >
            <span>{{ errorMsg }}</span>
            <button @click="clearError" class="underline shrink-0 cursor-pointer">关闭</button>
          </div>
          <div
            v-if="store.createdAgentToken.value"
            class="p-3.5 rounded-lg bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-[var(--intent-warning-text)] text-xs space-y-2"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="font-medium">外置 Agent Token（仅显示一次，请立即保存）</span>
              <button @click="store.createdAgentToken.value = ''" class="underline cursor-pointer">关闭</button>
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

          <VpnNodesView
            v-if="activeTab === 'vpns'"
            :vpns="store.vpns.value"
            @create="showCreateVPN = true"
            @select="(n) => (activeDrawerNodeId = n.id)"
            @toggle="store.toggleVPN"
            @copy="copyText"
          />

          <UsersView
            v-else-if="activeTab === 'users'"
            :users="store.users.value"
            :current-user-id="store.currentUser.value?.id"
            @create="showCreateUser = true"
            @assign-perm="(u) => (permModalUser = u)"
            @toggle-status="store.toggleUserStatus"
          />

          <AuditsView v-else :audits="store.audits.value" />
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
