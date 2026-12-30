<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api, type AuditLog, type User, type VPNNode } from './api'

const currentUser = ref<User | null>(null)
const activeTab = ref<'vpns' | 'users' | 'audits'>('vpns')
const theme = ref<'dark' | 'light'>(
  localStorage.getItem('vpn_manage_theme') === 'light' ? 'light' : 'dark'
)
const errorMsg = ref('')
const toastMsg = ref('')

function applyTheme(next: 'dark' | 'light') {
  theme.value = next
  document.documentElement.dataset.theme = next
  localStorage.setItem('vpn_manage_theme', next)
}

function toggleTheme() {
  applyTheme(theme.value === 'dark' ? 'light' : 'dark')
}

// 搜索与筛选状态
const vpnSearch = ref('')
const vpnStatusFilter = ref<'all' | 'connected' | 'stopped'>('all')
const userSearch = ref('')
const auditEventFilter = ref<'all' | 'dial' | 'login' | 'admin_change'>('all')

// 登录表单
const loginForm = reactive({ username: 'admin', password: '' })
const loginLoading = ref(false)

// 业务数据
const vpns = ref<VPNNode[]>([])
const users = ref<User[]>([])
const audits = ref<AuditLog[]>([])

// 统计数据（全部来自真实接口数据）
const onlineVPNCount = computed(() => vpns.value.filter((v) => v.status === 'connected').length)
const activeUserCount = computed(() => users.value.filter((u) => u.status === 'active').length)
const totalTrafficBytes = computed(() =>
  audits.value.reduce((acc, a) => acc + (a.bytes_up || 0) + (a.bytes_down || 0), 0)
)
const dialEventCount = computed(() => audits.value.filter((a) => a.event_type === 'dial').length)

const filteredVPNs = computed(() => {
  const q = vpnSearch.value.trim().toLowerCase()
  return vpns.value.filter((n) => {
    const matchStatus = vpnStatusFilter.value === 'all' || n.status === vpnStatusFilter.value
    const matchQuery =
      !q ||
      n.name.toLowerCase().includes(q) ||
      n.project_code.toLowerCase().includes(q) ||
      n.driver_type.toLowerCase().includes(q)
    return matchStatus && matchQuery
  })
})

const filteredUsers = computed(() => {
  const q = userSearch.value.trim().toLowerCase()
  return users.value.filter(
    (u) =>
      !q ||
      u.username.toLowerCase().includes(q) ||
      (u.display_name || '').toLowerCase().includes(q)
  )
})

const filteredAudits = computed(() => {
  if (auditEventFilter.value === 'all') return audits.value
  return audits.value.filter((a) => a.event_type === auditEventFilter.value)
})

// 新增 VPN 弹窗
const showCreateVPN = ref(false)
const createdAgentToken = ref('')
const vpnForm = reactive({
  name: '',
  project_code: '',
  description: '',
  driver_type: 'openvpn',
  runtime_mode: 'docker' as 'docker' | 'external',
  config_content: '',
  server_url: '',
  vpn_username: '',
  vpn_password: '',
  protocol_subtype: 'anyconnect',
  internal_proxy_addr: '',
  cidrsText: '10.10.0.0/16',
  domainsText: '',
})

const usesFileConfig = computed(
  () => vpnForm.driver_type === 'openvpn' || vpnForm.driver_type === 'wireguard'
)

watch(
  () => vpnForm.driver_type,
  (driver) => {
    vpnForm.runtime_mode = driver === 'external_agent' ? 'external' : 'docker'
  }
)

function handleConfigFileUpload(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    vpnForm.config_content = String(reader.result || '')
  }
  reader.readAsText(file)
}

// 新增用户弹窗
const showCreateUser = ref(false)
const userForm = reactive({
  username: '',
  password: '',
  display_name: '',
  role: 'user',
})

// 权限分配弹窗
const permModalUser = ref<User | null>(null)
const permSelectedIds = ref<number[]>([])

// 容器日志弹窗
const logModalTitle = ref('')
const logModalContent = ref('')
const showLogModal = ref(false)

function notify(msg: string) {
  toastMsg.value = msg
  setTimeout(() => {
    if (toastMsg.value === msg) toastMsg.value = ''
  }, 3500)
}

function copyText(text: string, label = '已复制到剪贴板') {
  navigator.clipboard?.writeText(text)
  notify(label)
}

async function handleLogin() {
  errorMsg.value = ''
  loginLoading.value = true
  try {
    const res = await api.login(loginForm.username, loginForm.password)
    if (res.user.role !== 'admin') {
      throw new Error('管理后台仅限管理员账号登录，普通用户请使用轻量化桌面客户端')
    }
    localStorage.setItem('vpn_manage_jwt', res.jwt)
    currentUser.value = res.user
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message || '登录失败'
  } finally {
    loginLoading.value = false
  }
}

async function handleLogout() {
  try {
    await api.logout()
  } catch {
    // 忽略登出异常
  }
  localStorage.removeItem('vpn_manage_jwt')
  currentUser.value = null
}

async function refreshAll() {
  try {
    const [vRes, uRes, aRes] = await Promise.all([
      api.listVPNs(),
      api.listUsers(),
      api.listAuditLogs(),
    ])
    vpns.value = vRes.items || []
    users.value = uRes.items || []
    audits.value = aRes.items || []
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

async function submitCreateVPN() {
  try {
    const cidrs = vpnForm.cidrsText
      .split(/[\n,]/)
      .map((s) => s.trim())
      .filter(Boolean)
    const domains = vpnForm.domainsText
      .split(/[\n,]/)
      .map((s) => s.trim())
      .filter(Boolean)

    let finalConfigContent = vpnForm.config_content
    if (!usesFileConfig.value) {
      const lines = [
        `SERVER=${vpnForm.server_url.trim()}`,
        `USERNAME=${vpnForm.vpn_username.trim()}`,
        `PASSWORD=${vpnForm.vpn_password}`,
      ]
      if (vpnForm.driver_type === 'openconnect') {
        lines.push(`PROTOCOL=${vpnForm.protocol_subtype}`)
      }
      finalConfigContent = lines.join('\n')
    }

    const res = await api.createVPN({
      name: vpnForm.name,
      project_code: vpnForm.project_code,
      description: vpnForm.description,
      driver_type: vpnForm.driver_type,
      runtime_mode: vpnForm.runtime_mode,
      config_content: finalConfigContent,
      internal_proxy_addr: vpnForm.internal_proxy_addr,
      route_rules: { cidrs, domains },
    })
    showCreateVPN.value = false
    if (res.agent_token) {
      createdAgentToken.value = res.agent_token
    }
    notify(`已创建 VPN 环境「${vpnForm.name}」`)
    vpnForm.name = ''
    vpnForm.project_code = ''
    vpnForm.config_content = ''
    vpnForm.server_url = ''
    vpnForm.vpn_username = ''
    vpnForm.vpn_password = ''
    vpnForm.internal_proxy_addr = ''
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

async function toggleVPN(node: VPNNode) {
  try {
    if (node.status === 'connected') {
      await api.stopVPN(node.id)
      notify(`已停止 ${node.name}`)
    } else {
      await api.startVPN(node.id)
      notify(`已启动 ${node.name}`)
    }
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
    await refreshAll()
  }
}

async function removeVPN(node: VPNNode) {
  if (!confirm(`确定删除 VPN 环境「${node.name}」吗？`)) return
  try {
    await api.deleteVPN(node.id)
    notify(`已删除 ${node.name}`)
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

async function openLogs(node: VPNNode) {
  logModalTitle.value = `${node.name} 容器日志`
  logModalContent.value = '正在拉取日志...'
  showLogModal.value = true
  try {
    const res = await api.getVPNLogs(node.id)
    logModalContent.value = res.logs || '(暂无日志输出)'
  } catch (err: any) {
    logModalContent.value = `读取失败: ${err.message}`
  }
}

async function submitCreateUser() {
  try {
    await api.createUser({ ...userForm })
    showCreateUser.value = false
    notify(`已创建成员 ${userForm.username}`)
    userForm.username = ''
    userForm.password = ''
    userForm.display_name = ''
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

async function toggleUserStatus(u: User) {
  const next = u.status === 'active' ? 'disabled' : 'active'
  try {
    await api.updateUserStatus(u.id, next)
    notify(`已将 ${u.username} 状态更新为${next === 'active' ? '正常' : '禁用'}`)
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

function openPermModal(u: User) {
  permModalUser.value = u
  permSelectedIds.value = [...(u.vpn_node_ids || [])]
}

async function savePermissions() {
  if (!permModalUser.value) return
  try {
    const res = await api.setUserPermissions(permModalUser.value.id, permSelectedIds.value)
    notify(
      `已更新 ${permModalUser.value.username} 的 VPN 权限` +
        (res.kicked_connections > 0 ? `（已强制断开 ${res.kicked_connections} 条旧连接）` : '')
    )
    permModalUser.value = null
    await refreshAll()
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

function formatBytes(n: number): string {
  if (!n) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let v = n
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(1)} ${units[i]}`
}

function parseRulesList(jsonStr: string): string[] {
  try {
    const r = JSON.parse(jsonStr || '{}')
    return [...(r.cidrs || []), ...(r.domains || [])]
  } catch {
    return []
  }
}

function driverLabel(driver: string): string {
  const map: Record<string, string> = {
    openvpn: 'OpenVPN',
    wireguard: 'WireGuard',
    openconnect: 'OpenConnect',
    fortivpn: 'FortiVPN',
    easyconnect: 'EasyConnect',
    external_agent: '外置 Agent (aTrust)',
  }
  return map[driver] || driver
}

function statusText(status: string): string {
  if (status === 'connected') return '已连接'
  if (status === 'stopped') return '已停止'
  if (status === 'error') return '异常'
  return status
}

onMounted(async () => {
  applyTheme(theme.value)
  if (localStorage.getItem('vpn_manage_jwt')) {
    try {
      const res = await api.me()
      if (res.user.role === 'admin') {
        currentUser.value = res.user
        await refreshAll()
      }
    } catch {
      localStorage.removeItem('vpn_manage_jwt')
    }
  }
})
</script>

<template>
  <!-- 登录页：瑞士极简双栏工程风 -->
  <div v-if="!currentUser" class="min-h-screen flex items-center justify-center p-6 relative">
    <button
      @click="toggleTheme"
      :aria-label="theme === 'dark' ? '切换为浅色模式' : '切换为深色模式'"
      class="btn-ghost fixed top-5 right-5 px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
    >
      <svg v-if="theme === 'dark'" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <circle cx="12" cy="12" r="4" />
        <path stroke-linecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
      </svg>
      <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
      </svg>
      <span>{{ theme === 'dark' ? '浅色模式' : '深色模式' }}</span>
    </button>
    <div class="w-full max-w-[400px] surface-panel p-8">
      <div class="flex items-center gap-3 mb-6 pb-6 border-b border-[var(--color-border)]">
        <div class="w-10 h-10 rounded-lg bg-[var(--color-primary)] border border-[var(--color-border-strong)] flex items-center justify-center shrink-0">
          <svg class="w-5 h-5 text-[var(--color-accent)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
          </svg>
        </div>
        <div class="min-w-0">
          <h1 class="text-lg font-semibold font-mono-code tracking-tight text-[var(--color-foreground)]">VPN-MANAGE</h1>
          <p class="text-xs text-[var(--color-muted-foreground)]">多项目 VPN 中转运维控制台</p>
        </div>
      </div>

      <div
        v-if="errorMsg"
        role="alert"
        class="mb-4 px-3.5 py-2.5 rounded-lg bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs"
      >
        {{ errorMsg }}
      </div>

      <form @submit.prevent="handleLogin" class="space-y-4">
        <div>
          <label for="login-user" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">
            管理员账号
          </label>
          <input
            id="login-user"
            v-model="loginForm.username"
            required
            autocomplete="username"
            class="field-control w-full px-3 py-2 text-sm"
          />
        </div>
        <div>
          <label for="login-pass" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">
            密码
          </label>
          <input
            id="login-pass"
            v-model="loginForm.password"
            type="password"
            required
            autocomplete="current-password"
            class="field-control w-full px-3 py-2 text-sm"
          />
        </div>
        <button
          type="submit"
          :disabled="loginLoading"
          class="btn-accent w-full py-2.5 text-sm font-semibold cursor-pointer disabled:opacity-50"
        >
          {{ loginLoading ? '正在验证...' : '登录控制台' }}
        </button>
      </form>
    </div>
  </div>

  <!-- 主控制台：App Shell 侧边栏布局 -->
  <div v-else class="min-h-screen flex">
    <!-- 固定左侧导航栏 -->
    <aside class="w-60 shrink-0 surface-sidebar flex flex-col justify-between p-4 sticky top-0 h-screen">
      <div class="space-y-6">
        <div class="flex items-center gap-2.5 px-2 pt-1">
          <div class="w-8 h-8 rounded-lg bg-[var(--color-primary)] border border-[var(--color-border-strong)] flex items-center justify-center shrink-0">
            <svg class="w-4 h-4 text-[var(--color-accent)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
            </svg>
          </div>
          <div class="min-w-0">
            <div class="font-mono-code font-semibold text-sm text-[var(--color-foreground)] truncate">VPN-MANAGE</div>
            <div class="text-[11px] text-[var(--color-muted-foreground)]">运维管控台</div>
          </div>
        </div>

        <nav aria-label="主导航" class="space-y-1">
          <button
            @click="activeTab = 'vpns'"
            :class="activeTab === 'vpns' ? 'nav-item-active' : 'nav-item'"
            class="w-full px-3 py-2.5 text-xs font-medium flex items-center justify-between cursor-pointer"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <rect x="3" y="4" width="18" height="6" rx="1.5" />
                <rect x="3" y="14" width="18" height="6" rx="1.5" />
              </svg>
              <span>VPN 环境节点</span>
            </span>
            <span class="font-mono-code text-[11px] opacity-80">{{ vpns.length }}</span>
          </button>

          <button
            @click="activeTab = 'users'"
            :class="activeTab === 'users' ? 'nav-item-active' : 'nav-item'"
            class="w-full px-3 py-2.5 text-xs font-medium flex items-center justify-between cursor-pointer"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M16 19v-1a4 4 0 00-4-4H7a4 4 0 00-4 4v1" />
                <circle cx="9.5" cy="7.5" r="3" />
                <path stroke-linecap="round" stroke-linejoin="round" d="M21 19v-1a3.5 3.5 0 00-2.5-3.35M16 4.65a3 3 0 010 5.7" />
              </svg>
              <span>成员与权限</span>
            </span>
            <span class="font-mono-code text-[11px] opacity-80">{{ users.length }}</span>
          </button>

          <button
            @click="activeTab = 'audits'"
            :class="activeTab === 'audits' ? 'nav-item-active' : 'nav-item'"
            class="w-full px-3 py-2.5 text-xs font-medium flex items-center justify-between cursor-pointer"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6M9 16h6M7 4h10a2 2 0 012 2v14l-3-2-3 2-3-2-3 2V6a2 2 0 012-2z" />
              </svg>
              <span>审计日志</span>
            </span>
            <span class="font-mono-code text-[11px] opacity-80">{{ audits.length }}</span>
          </button>
        </nav>
      </div>

      <!-- 侧边栏底部账号区 -->
      <div class="pt-4 border-t border-[var(--color-border)] space-y-2.5">
        <div class="px-2">
          <div class="text-xs font-medium text-[var(--color-foreground)] truncate">{{ currentUser.display_name || currentUser.username }}</div>
          <div class="text-[11px] font-mono-code text-[var(--color-muted-foreground)] truncate">{{ currentUser.username }}</div>
        </div>
        <button
          @click="toggleTheme"
          :aria-label="theme === 'dark' ? '切换为浅色模式' : '切换为深色模式'"
          class="btn-ghost w-full py-1.5 px-2.5 text-xs flex items-center justify-center gap-1.5 cursor-pointer"
        >
          <svg v-if="theme === 'dark'" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <circle cx="12" cy="12" r="4" />
            <path stroke-linecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
          </svg>
          <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
          </svg>
          <span>{{ theme === 'dark' ? '切换浅色模式' : '切换深色模式' }}</span>
        </button>
        <div class="grid grid-cols-2 gap-2">
          <button @click="refreshAll" class="btn-ghost py-1.5 text-xs cursor-pointer">刷新</button>
          <button @click="handleLogout" class="btn-danger-subtle py-1.5 text-xs cursor-pointer">退出</button>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="flex-1 min-w-0">
      <div class="max-w-6xl mx-auto px-6 py-6 space-y-5">
        <!-- 紧凑 KPI 状态带 -->
        <section aria-label="系统运行概览" class="grid grid-cols-2 lg:grid-cols-4 gap-3">
          <div class="surface-panel px-4 py-3.5">
            <div class="text-xs text-[var(--color-muted-foreground)]">在线通道</div>
            <div class="mt-1.5 flex items-baseline gap-1.5">
              <span class="text-2xl font-semibold font-mono-code text-[var(--color-accent)]">{{ onlineVPNCount }}</span>
              <span class="text-xs font-mono-code text-[var(--color-muted-foreground)]">/ {{ vpns.length }}</span>
            </div>
          </div>
          <div class="surface-panel px-4 py-3.5">
            <div class="text-xs text-[var(--color-muted-foreground)]">正常成员</div>
            <div class="mt-1.5 flex items-baseline gap-1.5">
              <span class="text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ activeUserCount }}</span>
              <span class="text-xs font-mono-code text-[var(--color-muted-foreground)]">/ {{ users.length }}</span>
            </div>
          </div>
          <div class="surface-panel px-4 py-3.5">
            <div class="text-xs text-[var(--color-muted-foreground)]">近期转发连接</div>
            <div class="mt-1.5 text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ dialEventCount }}</div>
          </div>
          <div class="surface-panel px-4 py-3.5">
            <div class="text-xs text-[var(--color-muted-foreground)]">累计中转流量</div>
            <div class="mt-1.5 text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ formatBytes(totalTrafficBytes) }}</div>
          </div>
        </section>

        <!-- 状态反馈条 -->
        <div
          v-if="toastMsg"
          role="status"
          class="px-4 py-2.5 rounded-lg bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] text-[var(--color-accent-text)] text-xs"
        >
          {{ toastMsg }}
        </div>
        <div
          v-if="errorMsg"
          role="alert"
          class="px-4 py-2.5 rounded-lg bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs flex justify-between items-center"
        >
          <span>{{ errorMsg }}</span>
          <button @click="errorMsg = ''" class="underline cursor-pointer">关闭</button>
        </div>
        <div
          v-if="createdAgentToken"
          class="p-4 rounded-lg bg-[var(--color-warning-subtle)] border border-[var(--color-warning-border)] text-[var(--color-warning-text)] text-xs space-y-2"
        >
          <div class="flex items-center justify-between">
            <span class="font-medium">外置 Agent Token（仅显示一次，请妥善保存）</span>
            <button @click="createdAgentToken = ''" class="underline cursor-pointer">关闭提示</button>
          </div>
          <div class="flex items-center gap-2">
            <code class="flex-1 px-3 py-2 rounded bg-[var(--color-background)] border border-[var(--color-border-strong)] font-mono-code text-[var(--color-warning-text)] select-all">
              {{ createdAgentToken }}
            </code>
            <button @click="copyText(createdAgentToken, '已复制 Agent Token')" class="btn-primary px-3 py-2 text-xs cursor-pointer">
              复制
            </button>
          </div>
        </div>

        <!-- 视图 1：VPN 环境节点 -->
        <section v-if="activeTab === 'vpns'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2.5 flex-1 min-w-[240px]">
              <input
                v-model="vpnSearch"
                type="search"
                aria-label="搜索 VPN 环境"
                placeholder="搜索环境名称、项目代号或协议..."
                class="field-control w-full max-w-xs px-3 py-2 text-xs"
              />
              <select v-model="vpnStatusFilter" aria-label="按状态筛选" class="field-control px-3 py-2 text-xs cursor-pointer">
                <option value="all">全部状态</option>
                <option value="connected">已连接</option>
                <option value="stopped">已停止</option>
              </select>
            </div>
            <button @click="showCreateVPN = true" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">
              新增 VPN 环境
            </button>
          </div>

          <div class="surface-panel overflow-x-auto">
            <table class="w-full text-left border-collapse">
              <thead class="bg-[var(--color-muted)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
                <tr>
                  <th class="px-4 py-3 font-medium">环境名称</th>
                  <th class="px-4 py-3 font-medium">协议与运行方式</th>
                  <th class="px-4 py-3 font-medium">状态</th>
                  <th class="px-4 py-3 font-medium">接管网段与域名</th>
                  <th class="px-4 py-3 font-medium">内部出口</th>
                  <th class="px-4 py-3 font-medium text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--color-border)] text-xs">
                <tr v-if="filteredVPNs.length === 0">
                  <td colspan="6" class="px-4 py-12 text-center text-[var(--color-muted-foreground)]">
                    暂无匹配的 VPN 环境，点击右上角「新增 VPN 环境」添加配置
                  </td>
                </tr>
                <tr v-for="node in filteredVPNs" :key="node.id" class="row-hover">
                  <td class="px-4 py-3.5 align-top">
                    <div class="font-medium text-sm text-[var(--color-foreground)]">{{ node.name }}</div>
                    <div v-if="node.project_code" class="font-mono-code text-[11px] text-[var(--color-muted-foreground)] mt-0.5">
                      {{ node.project_code }}
                    </div>
                    <div v-if="node.last_error" class="text-[11px] text-[var(--color-destructive-text)] mt-1 max-w-xs truncate" :title="node.last_error">
                      {{ node.last_error }}
                    </div>
                  </td>
                  <td class="px-4 py-3.5 align-top">
                    <div class="text-[var(--color-foreground)]">{{ driverLabel(node.driver_type) }}</div>
                    <div class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5">
                      {{ node.runtime_mode === 'docker' ? 'Docker 隔离容器' : '外置虚拟机 Agent' }}
                    </div>
                  </td>
                  <td class="px-4 py-3.5 align-top">
                    <span
                      :class="{
                        'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]': node.status === 'connected',
                        'bg-[var(--color-destructive-subtle)] text-[var(--color-destructive-text)] border-[var(--color-destructive-border)]': node.status === 'error',
                        'bg-[var(--color-muted)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]': node.status === 'stopped',
                      }"
                      class="inline-block px-2 py-0.5 rounded border text-[11px] font-medium"
                    >
                      {{ statusText(node.status) }}
                    </span>
                  </td>
                  <td class="px-4 py-3.5 align-top">
                    <div class="flex flex-wrap gap-1.5 max-w-xs">
                      <span
                        v-for="rule in parseRulesList(node.route_rules_json)"
                        :key="rule"
                        class="px-2 py-0.5 rounded bg-[var(--color-background)] border border-[var(--color-border)] font-mono-code text-[11px] text-[var(--color-foreground)]"
                      >
                        {{ rule }}
                      </span>
                      <span v-if="parseRulesList(node.route_rules_json).length === 0" class="text-[var(--color-muted-foreground)]">
                        未配置
                      </span>
                    </div>
                  </td>
                  <td class="px-4 py-3.5 align-top font-mono-code text-[var(--color-muted-foreground)]">
                    {{ node.internal_proxy_addr || '等待上报' }}
                  </td>
                  <td class="px-4 py-3.5 align-top text-right whitespace-nowrap space-x-1.5">
                    <button
                      @click="toggleVPN(node)"
                      :class="node.status === 'connected' ? 'btn-ghost' : 'btn-primary'"
                      class="px-2.5 py-1.5 text-xs cursor-pointer"
                    >
                      {{ node.status === 'connected' ? '停止' : '启动' }}
                    </button>
                    <button
                      v-if="node.runtime_mode === 'docker'"
                      @click="openLogs(node)"
                      class="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer"
                    >
                      日志
                    </button>
                    <button @click="removeVPN(node)" class="btn-danger-subtle px-2.5 py-1.5 text-xs cursor-pointer">
                      删除
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- 视图 2：成员与权限 -->
        <section v-if="activeTab === 'users'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <input
              v-model="userSearch"
              type="search"
              aria-label="搜索成员账号"
              placeholder="搜索用户名或姓名..."
              class="field-control w-full max-w-xs px-3 py-2 text-xs"
            />
            <button @click="showCreateUser = true" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">
              新增成员
            </button>
          </div>

          <div class="surface-panel overflow-x-auto">
            <table class="w-full text-left border-collapse">
              <thead class="bg-[var(--color-muted)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
                <tr>
                  <th class="px-4 py-3 font-medium">成员</th>
                  <th class="px-4 py-3 font-medium">角色</th>
                  <th class="px-4 py-3 font-medium">状态</th>
                  <th class="px-4 py-3 font-medium">已分配 VPN 环境</th>
                  <th class="px-4 py-3 font-medium text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--color-border)] text-xs">
                <tr v-for="u in filteredUsers" :key="u.id" class="row-hover">
                  <td class="px-4 py-3.5">
                    <div class="font-medium text-sm text-[var(--color-foreground)]">{{ u.display_name || u.username }}</div>
                    <div class="font-mono-code text-[11px] text-[var(--color-muted-foreground)]">{{ u.username }}</div>
                  </td>
                  <td class="px-4 py-3.5 text-[var(--color-foreground)]">{{ u.role === 'admin' ? '管理员' : '普通成员' }}</td>
                  <td class="px-4 py-3.5">
                    <span
                      :class="
                        u.status === 'active'
                          ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                          : 'bg-[var(--color-destructive-subtle)] text-[var(--color-destructive-text)] border-[var(--color-destructive-border)]'
                      "
                      class="inline-block px-2 py-0.5 rounded border text-[11px] font-medium"
                    >
                      {{ u.status === 'active' ? '正常' : '已禁用' }}
                    </span>
                  </td>
                  <td class="px-4 py-3.5 font-mono-code text-[var(--color-foreground)]">
                    {{ u.role === 'admin' ? '全部环境' : `${u.vpn_node_ids?.length || 0} 个` }}
                  </td>
                  <td class="px-4 py-3.5 text-right whitespace-nowrap space-x-1.5">
                    <button
                      v-if="u.role !== 'admin'"
                      @click="openPermModal(u)"
                      class="btn-primary px-2.5 py-1.5 text-xs cursor-pointer"
                    >
                      分配 VPN
                    </button>
                    <button
                      v-if="u.id !== currentUser?.id"
                      @click="toggleUserStatus(u)"
                      class="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer"
                    >
                      {{ u.status === 'active' ? '禁用' : '启用' }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- 视图 3：审计日志 -->
        <section v-if="activeTab === 'audits'" class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <select v-model="auditEventFilter" aria-label="筛选审计事件类型" class="field-control px-3 py-2 text-xs cursor-pointer">
              <option value="all">全部事件</option>
              <option value="dial">代理转发 (dial)</option>
              <option value="login">账号登录 (login)</option>
              <option value="admin_change">权限变更 (admin_change)</option>
            </select>
            <span class="text-xs text-[var(--color-muted-foreground)]">最近 200 条记录</span>
          </div>

          <div class="surface-panel overflow-x-auto">
            <table class="w-full text-left border-collapse text-xs">
              <thead class="bg-[var(--color-muted)] border-b border-[var(--color-border)] text-[var(--color-muted-foreground)]">
                <tr>
                  <th class="px-4 py-3 font-medium">时间</th>
                  <th class="px-4 py-3 font-medium">用户</th>
                  <th class="px-4 py-3 font-medium">事件</th>
                  <th class="px-4 py-3 font-medium">VPN 环境</th>
                  <th class="px-4 py-3 font-medium">目标地址</th>
                  <th class="px-4 py-3 font-medium">上行 / 下行</th>
                  <th class="px-4 py-3 font-medium">来源 IP</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--color-border)] text-[var(--color-foreground)]">
                <tr v-for="a in filteredAudits" :key="a.id" class="row-hover">
                  <td class="px-4 py-2.5 whitespace-nowrap font-mono-code text-[var(--color-muted-foreground)]">
                    {{ new Date(a.created_at).toLocaleString() }}
                  </td>
                  <td class="px-4 py-2.5 font-medium text-[var(--color-foreground)]">{{ a.username }}</td>
                  <td class="px-4 py-2.5 font-mono-code">{{ a.event_type }}</td>
                  <td class="px-4 py-2.5">{{ a.vpn_name || '-' }}</td>
                  <td class="px-4 py-2.5 font-mono-code">{{ a.target_addr || '-' }}</td>
                  <td class="px-4 py-2.5 font-mono-code">{{ formatBytes(a.bytes_up) }} / {{ formatBytes(a.bytes_down) }}</td>
                  <td class="px-4 py-2.5 font-mono-code text-[var(--color-muted-foreground)]">{{ a.client_ip }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </main>

    <!-- 弹窗：新增 VPN 环境（无嵌套卡片，细分割线分组） -->
    <div v-if="showCreateVPN" class="fixed inset-0 bg-[var(--color-overlay)] flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-vpn-title" class="w-full max-w-xl surface-panel p-6 space-y-5 max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between pb-3 border-b border-[var(--color-border)]">
          <h2 id="dlg-vpn-title" class="text-base font-semibold text-[var(--color-foreground)]">新增 VPN 环境</h2>
          <button @click="showCreateVPN = false" aria-label="关闭弹窗" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">
            关闭
          </button>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5 text-xs">
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">环境名称 *</label>
            <input v-model="vpnForm.name" placeholder="例如：甲方A 生产内网" class="field-control w-full px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">项目代号</label>
            <input v-model="vpnForm.project_code" placeholder="proj-a" class="field-control w-full px-3 py-2 text-sm font-mono-code" />
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">VPN 协议类型</label>
            <select v-model="vpnForm.driver_type" class="field-control w-full px-3 py-2 text-sm cursor-pointer">
              <option value="openvpn">OpenVPN</option>
              <option value="wireguard">WireGuard</option>
              <option value="openconnect">Cisco AnyConnect / OpenConnect</option>
              <option value="fortivpn">FortiClient (openfortivpn)</option>
              <option value="easyconnect">深信服 EasyConnect</option>
              <option value="external_agent">外置 VM Agent (aTrust / SecoClient)</option>
            </select>
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">运行方式</label>
            <select v-model="vpnForm.runtime_mode" class="field-control w-full px-3 py-2 text-sm cursor-pointer">
              <option value="docker">Docker 隔离容器</option>
              <option value="external">外置虚拟机 Agent</option>
            </select>
          </div>
        </div>

        <!-- 凭据与配置区（使用边框分隔而非卡片套卡片） -->
        <div class="pt-4 border-t border-[var(--color-border)] space-y-3.5 text-xs">
          <template v-if="usesFileConfig">
            <div class="flex items-center justify-between">
              <label class="text-[var(--color-muted-foreground)]">
                {{ vpnForm.driver_type === 'openvpn' ? 'OpenVPN 配置文件 (.ovpn)' : 'WireGuard 配置文件 (wg0.conf)' }}
              </label>
              <label class="btn-primary px-2.5 py-1 text-xs cursor-pointer">
                导入本地文件
                <input type="file" accept=".ovpn,.conf,.txt" @change="handleConfigFileUpload" class="hidden" />
              </label>
            </div>
            <textarea
              v-model="vpnForm.config_content"
              rows="5"
              class="field-control w-full px-3 py-2 font-mono-code text-xs"
              placeholder="粘贴配置文件内容或点击右上角导入，入库前自动 AES-256-GCM 加密"
            ></textarea>
          </template>

          <template v-else>
            <p v-if="vpnForm.runtime_mode === 'external'" class="text-[var(--color-warning-text)] leading-relaxed">
              aTrust / SecoClient 需在公司虚拟机中登录官方客户端并运行 vpn-agent；下方填写的接入链接与账号密码将加密托管。
            </p>
            <div>
              <label class="block text-[var(--color-muted-foreground)] mb-1.5">VPN 接入链接 / 服务器地址 *</label>
              <input v-model="vpnForm.server_url" placeholder="https://vpn.client-a.com:443" class="field-control w-full px-3 py-2 text-sm font-mono-code" />
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
              <div>
                <label class="block text-[var(--color-muted-foreground)] mb-1.5">VPN 登录账号</label>
                <input v-model="vpnForm.vpn_username" placeholder="甲方分配的用户名" class="field-control w-full px-3 py-2 text-sm" />
              </div>
              <div>
                <label class="block text-[var(--color-muted-foreground)] mb-1.5">VPN 登录密码（加密存储）</label>
                <input v-model="vpnForm.vpn_password" type="password" placeholder="输入密码" class="field-control w-full px-3 py-2 text-sm" />
              </div>
            </div>
            <div v-if="vpnForm.driver_type === 'openconnect'">
              <label class="block text-[var(--color-muted-foreground)] mb-1.5">OpenConnect 兼容协议</label>
              <select v-model="vpnForm.protocol_subtype" class="field-control w-full px-3 py-2 text-sm cursor-pointer">
                <option value="anyconnect">Cisco AnyConnect (anyconnect)</option>
                <option value="gp">Palo Alto GlobalProtect (gp)</option>
                <option value="pulse">Pulse Connect Secure (pulse)</option>
                <option value="fortinet">Fortinet SSL VPN (fortinet)</option>
              </select>
            </div>
            <div v-if="vpnForm.runtime_mode === 'external'">
              <label class="block text-[var(--color-muted-foreground)] mb-1.5">外置 Agent 内部 SOCKS5 地址（可留空，等待心跳自动上报）</label>
              <input v-model="vpnForm.internal_proxy_addr" placeholder="192.168.10.50:1080" class="field-control w-full px-3 py-2 text-sm font-mono-code" />
            </div>
          </template>
        </div>

        <!-- 路由分流规则区 -->
        <div class="pt-4 border-t border-[var(--color-border)] grid grid-cols-1 sm:grid-cols-2 gap-3.5 text-xs">
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">接管内网网段 CIDR（逗号或换行分隔）</label>
            <textarea v-model="vpnForm.cidrsText" rows="2" class="field-control w-full px-3 py-2 font-mono-code text-xs"></textarea>
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1.5">接管内网域名后缀（逗号或换行分隔）</label>
            <textarea v-model="vpnForm.domainsText" rows="2" placeholder="internal.client-a.com" class="field-control w-full px-3 py-2 font-mono-code text-xs"></textarea>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-3 border-t border-[var(--color-border)]">
          <button @click="showCreateVPN = false" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
          <button @click="submitCreateVPN" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">创建环境</button>
        </div>
      </div>
    </div>

    <!-- 弹窗：新增成员 -->
    <div v-if="showCreateUser" class="fixed inset-0 bg-[var(--color-overlay)] flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-user-title" class="w-full max-w-md surface-panel p-6 space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-[var(--color-border)]">
          <h2 id="dlg-user-title" class="text-base font-semibold text-[var(--color-foreground)]">新增成员账号</h2>
          <button @click="showCreateUser = false" aria-label="关闭弹窗" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">关闭</button>
        </div>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1">用户名 *</label>
            <input v-model="userForm.username" class="field-control w-full px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1">显示姓名</label>
            <input v-model="userForm.display_name" class="field-control w-full px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1">初始密码（至少 6 位）*</label>
            <input v-model="userForm.password" type="password" class="field-control w-full px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-[var(--color-muted-foreground)] mb-1">角色</label>
            <select v-model="userForm.role" class="field-control w-full px-3 py-2 text-sm cursor-pointer">
              <option value="user">普通成员</option>
              <option value="admin">管理员</option>
            </select>
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-3 border-t border-[var(--color-border)]">
          <button @click="showCreateUser = false" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
          <button @click="submitCreateUser" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">创建成员</button>
        </div>
      </div>
    </div>

    <!-- 弹窗：分配 VPN 权限 -->
    <div v-if="permModalUser" class="fixed inset-0 bg-[var(--color-overlay)] flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-perm-title" class="w-full max-w-md surface-panel p-6 space-y-4">
        <div class="pb-3 border-b border-[var(--color-border)]">
          <h2 id="dlg-perm-title" class="text-base font-semibold text-[var(--color-foreground)]">
            分配权限：{{ permModalUser.display_name || permModalUser.username }}
          </h2>
          <p class="text-xs text-[var(--color-muted-foreground)] mt-1">取消勾选后网关将立即断开该成员的活跃隧道</p>
        </div>
        <div class="divide-y divide-[var(--color-border)] max-h-72 overflow-y-auto border border-[var(--color-border)] rounded-lg">
          <label
            v-for="node in vpns"
            :key="node.id"
            class="flex items-center justify-between gap-3 px-3.5 py-2.5 row-hover cursor-pointer"
          >
            <span class="flex items-center gap-3 min-w-0">
              <input type="checkbox" :value="node.id" v-model="permSelectedIds" class="w-4 h-4 accent-emerald-500 cursor-pointer" />
              <span class="min-w-0">
                <span class="block text-sm font-medium text-[var(--color-foreground)] truncate">{{ node.name }}</span>
                <span class="block text-[11px] text-[var(--color-muted-foreground)]">{{ driverLabel(node.driver_type) }}</span>
              </span>
            </span>
            <span class="text-[11px] text-[var(--color-muted-foreground)] shrink-0">{{ statusText(node.status) }}</span>
          </label>
        </div>
        <div class="flex justify-end gap-2 pt-3 border-t border-[var(--color-border)]">
          <button @click="permModalUser = null" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
          <button @click="savePermissions" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">保存并生效</button>
        </div>
      </div>
    </div>

    <!-- 弹窗：容器日志 -->
    <div v-if="showLogModal" class="fixed inset-0 bg-[var(--color-overlay)] flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-3xl surface-panel p-6 space-y-3">
        <div class="flex justify-between items-center pb-3 border-b border-[var(--color-border)]">
          <h2 class="text-base font-semibold text-[var(--color-foreground)]">{{ logModalTitle }}</h2>
          <button @click="showLogModal = false" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">关闭</button>
        </div>
        <pre class="p-4 rounded-lg bg-[var(--color-background)] border border-[var(--color-border)] text-xs text-[var(--color-foreground)] font-mono-code max-h-[65vh] overflow-auto whitespace-pre-wrap leading-relaxed">{{ logModalContent }}</pre>
      </div>
    </div>
  </div>
</template>
