<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { api, type AuditLog, type User, type VPNNode } from './api'

const currentUser = ref<User | null>(null)
const activeTab = ref<'vpns' | 'users' | 'audits'>('vpns')
const mobileNavOpen = ref(false)
const theme = ref<'dark' | 'light'>(
  localStorage.getItem('vpn_manage_theme') === 'light' ? 'light' : 'dark'
)
const errorMsg = ref('')
const toastMsg = ref('')
const showLoginPassword = ref(false)

function applyTheme(next: 'dark' | 'light') {
  theme.value = next
  document.documentElement.dataset.theme = next
  localStorage.setItem('vpn_manage_theme', next)
}

function toggleTheme() {
  applyTheme(theme.value === 'dark' ? 'light' : 'dark')
}

function switchTab(tab: 'vpns' | 'users' | 'audits') {
  activeTab.value = tab
  mobileNavOpen.value = false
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
const onlineVPWRatio = computed(() =>
  vpns.value.length === 0 ? 0 : Math.round((onlineVPNCount.value / vpns.value.length) * 100)
)
const activeUserCount = computed(() => users.value.filter((u) => u.status === 'active').length)
const activeUserRatio = computed(() =>
  users.value.length === 0 ? 0 : Math.round((activeUserCount.value / users.value.length) * 100)
)
const totalTrafficBytes = computed(() =>
  audits.value.reduce((acc, a) => acc + (a.bytes_up || 0) + (a.bytes_down || 0), 0)
)
const dialEventCount = computed(() => audits.value.filter((a) => a.event_type === 'dial').length)

const headerMeta = computed(() => {
  if (activeTab.value === 'vpns') {
    return {
      title: 'VPN 环境节点',
      desc: '集中调度 Docker 容器与外置 VM Agent，统一管理分流规则与出口地址',
    }
  }
  if (activeTab.value === 'users') {
    return {
      title: '成员与权限',
      desc: '按项目维度精细分配访问授权，撤销权限后网关将即时断开活跃隧道',
    }
  }
  return {
    title: '审计日志',
    desc: '追踪登录认证、代理转发目标与上下行中转流量，满足安全合规溯源',
  }
})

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
const logCopied = ref(false)

// 键盘无障碍：ESC 关闭任意弹窗或抽屉
function handleGlobalKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  if (showLogModal.value) {
    showLogModal.value = false
  } else if (permModalUser.value) {
    permModalUser.value = null
  } else if (showCreateUser.value) {
    showCreateUser.value = false
  } else if (showCreateVPN.value) {
    showCreateVPN.value = false
  } else if (mobileNavOpen.value) {
    mobileNavOpen.value = false
  }
}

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

function copyLogContent() {
  navigator.clipboard?.writeText(logModalContent.value)
  logCopied.value = true
  notify('已复制容器日志')
  setTimeout(() => (logCopied.value = false), 2000)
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
  logCopied.value = false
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

function driverBadgeTone(driver: string): string {
  switch (driver) {
    case 'openvpn':
      return 'bg-amber-500/10 text-amber-500 border-amber-500/25'
    case 'wireguard':
      return 'bg-rose-500/10 text-rose-500 border-rose-500/25'
    case 'openconnect':
      return 'bg-sky-500/10 text-sky-500 border-sky-500/25'
    case 'external_agent':
      return 'bg-emerald-500/10 text-emerald-500 border-emerald-500/25'
    case 'easyconnect':
      return 'bg-teal-500/10 text-teal-500 border-teal-500/25'
    default:
      return 'bg-indigo-500/10 text-indigo-500 border-indigo-500/25'
  }
}

function statusText(status: string): string {
  if (status === 'connected') return '已连接'
  if (status === 'stopped') return '已停止'
  if (status === 'error') return '异常'
  return status
}

function auditBadgeClass(eventType: string): string {
  if (eventType === 'dial') {
    return 'bg-[var(--color-primary-subtle)] text-[var(--color-primary-text)] border-[var(--color-primary-border)]'
  }
  if (eventType === 'login') {
    return 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
  }
  return 'bg-[var(--color-warning-subtle)] text-[var(--color-warning-text)] border-[var(--color-warning-border)]'
}

function userInitial(u: User): string {
  const label = (u.display_name || u.username || 'U').trim()
  return label.slice(0, 1).toUpperCase()
}

onMounted(async () => {
  applyTheme(theme.value)
  window.addEventListener('keydown', handleGlobalKeydown)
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

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <!-- 登录页：双栏精密工程安全网关风 -->
  <div v-if="!currentUser" class="min-h-screen flex ops-grid-bg relative">
    <button
      @click="toggleTheme"
      :aria-label="theme === 'dark' ? '切换为浅色模式' : '切换为深色模式'"
      class="btn-ghost fixed top-5 right-5 z-20 px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer bg-[var(--color-card)]/80 backdrop-blur"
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

    <!-- 左侧品牌与安全能力展示区（桌面端） -->
    <div class="hidden lg:flex lg:w-[48%] flex-col justify-between p-12 border-r border-[var(--color-border)] bg-[var(--color-sidebar)]/70 relative overflow-hidden">
      <div class="flex items-center gap-3 relative z-10">
        <div class="w-10 h-10 rounded-xl overflow-hidden shrink-0 shadow-sm ring-1 ring-white/10">
          <svg class="w-full h-full" viewBox="0 0 40 40" fill="none" aria-hidden="true">
            <rect width="40" height="40" fill="#0B1120" />
            <path d="M20 7.5L30.8 13.75V26.25L20 32.5L9.2 26.25V13.75L20 7.5Z" stroke="#38BDF8" stroke-width="2.2" stroke-linejoin="round" />
            <path d="M20 12.2V20M20 20L13.4 23.9M20 20L26.6 23.9" stroke="#60A5FA" stroke-width="1.8" stroke-linecap="round" opacity="0.88" />
            <circle cx="20" cy="12" r="2.2" fill="#38BDF8" />
            <circle cx="13.2" cy="24" r="2.2" fill="#38BDF8" />
            <circle cx="26.8" cy="24" r="2.2" fill="#38BDF8" />
            <circle cx="20" cy="20" r="3.4" fill="#10B981" stroke="#0B1120" stroke-width="1.2" />
          </svg>
        </div>
        <div>
          <div class="font-mono-code font-semibold text-base tracking-tight text-[var(--color-foreground)]">MeshGate</div>
          <div class="text-xs text-[var(--color-muted-foreground)]">多项目 VPN 统一管控平台</div>
        </div>
      </div>

      <div class="space-y-8 relative z-10 max-w-md">
        <div class="space-y-3">
          <div class="inline-flex items-center gap-2 px-2.5 py-1 rounded-full border border-[var(--color-accent-border)] bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] text-xs font-medium">
            <span class="w-1.5 h-1.5 rounded-full status-dot-live"></span>
            <span>零冲突并发分流架构</span>
          </div>
          <h1 class="text-3xl font-semibold tracking-tight text-[var(--color-foreground)] leading-tight">
            一次登录、按权分发、<br />多项目内网统一纳管
          </h1>
          <p class="text-sm text-[var(--color-muted-foreground)] leading-relaxed">
            将 OpenVPN、WireGuard、OpenConnect 及深信服 aTrust 等异构客户端集中托管于服务端容器与外置 Agent，统一输出鉴权网关。
          </p>
        </div>

        <div class="space-y-3">
          <div class="surface-panel p-4 flex items-start gap-3.5">
            <div class="w-9 h-9 rounded-lg bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] flex items-center justify-center shrink-0">
              <svg class="w-4 h-4 text-[var(--color-primary-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M5 12h14M12 5l7 7-7 7" />
              </svg>
            </div>
            <div>
              <div class="text-sm font-medium text-[var(--color-foreground)]">单端口 HTTP / SOCKS5 网关</div>
              <div class="text-xs text-[var(--color-muted-foreground)] mt-0.5">端口 :10800 兼容多协议客户端与 optional TLS 加密转发</div>
            </div>
          </div>

          <div class="surface-panel p-4 flex items-start gap-3.5">
            <div class="w-9 h-9 rounded-lg bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] flex items-center justify-center shrink-0">
              <svg class="w-4 h-4 text-[var(--color-accent-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
              </svg>
            </div>
            <div>
              <div class="text-sm font-medium text-[var(--color-foreground)]">RBAC 细粒度权限与即时踢线</div>
              <div class="text-xs text-[var(--color-muted-foreground)] mt-0.5">撤销授权或账号登出后，网关立即切断对应活跃隧道</div>
            </div>
          </div>

          <div class="surface-panel p-4 flex items-start gap-3.5">
            <div class="w-9 h-9 rounded-lg bg-[var(--color-warning-subtle)] border border-[var(--color-warning-border)] flex items-center justify-center shrink-0">
              <svg class="w-4 h-4 text-[var(--color-warning-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
              </svg>
            </div>
            <div>
              <div class="text-sm font-medium text-[var(--color-foreground)]">AES-256-GCM 加密与流量审计</div>
              <div class="text-xs text-[var(--color-muted-foreground)] mt-0.5">所有 VPN 凭据加密落库，全量记录目标地址与字节流量</div>
            </div>
          </div>
        </div>
      </div>

      <div class="text-xs text-[var(--color-subtle-foreground)] font-mono-code relative z-10">
        REST API :8080 · Gateway :10800 · Web Console
      </div>
    </div>

    <!-- 右侧登录表单区 -->
    <div class="flex-1 flex items-center justify-center p-6">
      <div class="w-full max-w-[400px] surface-panel p-8 space-y-6">
        <div class="flex items-center gap-3 lg:hidden pb-5 border-b border-[var(--color-border)]">
          <div class="w-10 h-10 rounded-xl overflow-hidden shrink-0 shadow-sm ring-1 ring-white/10">
            <svg class="w-full h-full" viewBox="0 0 40 40" fill="none" aria-hidden="true">
              <rect width="40" height="40" fill="#0B1120" />
              <path d="M20 7.5L30.8 13.75V26.25L20 32.5L9.2 26.25V13.75L20 7.5Z" stroke="#38BDF8" stroke-width="2.2" stroke-linejoin="round" />
              <path d="M20 12.2V20M20 20L13.4 23.9M20 20L26.6 23.9" stroke="#60A5FA" stroke-width="1.8" stroke-linecap="round" opacity="0.88" />
              <circle cx="20" cy="12" r="2.2" fill="#38BDF8" />
              <circle cx="13.2" cy="24" r="2.2" fill="#38BDF8" />
              <circle cx="26.8" cy="24" r="2.2" fill="#38BDF8" />
              <circle cx="20" cy="20" r="3.4" fill="#10B981" stroke="#0B1120" stroke-width="1.2" />
            </svg>
          </div>
          <div>
            <div class="font-mono-code font-semibold text-base text-[var(--color-foreground)]">MeshGate</div>
            <div class="text-xs text-[var(--color-muted-foreground)]">多项目 VPN 中转运维控制台</div>
          </div>
        </div>

        <div class="space-y-1">
          <h2 class="text-xl font-semibold tracking-tight text-[var(--color-foreground)]">登录管理控制台</h2>
          <p class="text-xs text-[var(--color-muted-foreground)]">仅限管理员账号访问，普通成员请使用桌面客户端</p>
        </div>

        <div
          v-if="errorMsg"
          role="alert"
          class="px-3.5 py-2.5 rounded-lg bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs flex items-start gap-2"
        >
          <svg class="w-4 h-4 shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
          </svg>
          <span>{{ errorMsg }}</span>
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
              placeholder="请输入管理员用户名"
              class="field-control w-full px-3.5 py-2.5 text-sm"
            />
          </div>
          <div>
            <label for="login-pass" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">
              密码
            </label>
            <div class="relative">
              <input
                id="login-pass"
                v-model="loginForm.password"
                :type="showLoginPassword ? 'text' : 'password'"
                required
                autocomplete="current-password"
                placeholder="请输入密码"
                class="field-control w-full pl-3.5 pr-10 py-2.5 text-sm"
              />
              <button
                type="button"
                @click="showLoginPassword = !showLoginPassword"
                :aria-label="showLoginPassword ? '隐藏密码' : '显示密码'"
                class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer"
              >
                <svg v-if="showLoginPassword" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M3 3l18 18" />
                </svg>
                <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                  <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                </svg>
              </button>
            </div>
          </div>
          <button
            type="submit"
            :disabled="loginLoading"
            class="btn-primary w-full py-2.5 text-sm font-semibold cursor-pointer disabled:opacity-50"
          >
            {{ loginLoading ? '正在验证身份...' : '登录控制台' }}
          </button>
        </form>
      </div>
    </div>
  </div>

  <!-- 主控制台：响应式 App Shell -->
  <div v-else class="min-h-screen flex bg-[var(--color-background)]">
    <!-- 移动端侧边栏遮罩 -->
    <div
      v-if="mobileNavOpen"
      @click="mobileNavOpen = false"
      class="fixed inset-0 bg-[var(--color-overlay)] z-40 lg:hidden"
    ></div>

    <!-- 左侧导航栏（桌面固定，移动端抽屉） -->
    <aside
      :class="mobileNavOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
      class="fixed lg:sticky top-0 left-0 z-50 w-64 shrink-0 surface-sidebar flex flex-col justify-between p-4 h-screen transition-transform duration-200"
    >
      <div class="space-y-6">
        <div class="flex items-center justify-between px-2 pt-1">
          <div class="flex items-center gap-2.5 min-w-0">
            <div class="w-9 h-9 rounded-xl overflow-hidden shrink-0 ring-1 ring-white/10">
              <svg class="w-full h-full" viewBox="0 0 40 40" fill="none" aria-hidden="true">
                <rect width="40" height="40" fill="#0B1120" />
                <path d="M20 7.5L30.8 13.75V26.25L20 32.5L9.2 26.25V13.75L20 7.5Z" stroke="#38BDF8" stroke-width="2.2" stroke-linejoin="round" />
                <path d="M20 12.2V20M20 20L13.4 23.9M20 20L26.6 23.9" stroke="#60A5FA" stroke-width="1.8" stroke-linecap="round" opacity="0.88" />
                <circle cx="20" cy="12" r="2.2" fill="#38BDF8" />
                <circle cx="13.2" cy="24" r="2.2" fill="#38BDF8" />
                <circle cx="26.8" cy="24" r="2.2" fill="#38BDF8" />
                <circle cx="20" cy="20" r="3.4" fill="#10B981" stroke="#0B1120" stroke-width="1.2" />
              </svg>
            </div>
            <div class="min-w-0">
              <div class="font-mono-code font-semibold text-sm text-[var(--color-foreground)] truncate">MeshGate</div>
              <div class="text-[11px] text-[var(--color-muted-foreground)]">运维管控台</div>
            </div>
          </div>
          <button
            @click="mobileNavOpen = false"
            aria-label="关闭导航菜单"
            class="lg:hidden btn-ghost p-1.5 cursor-pointer"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <nav aria-label="主导航" class="space-y-1">
          <div class="px-3 pb-1.5 text-[11px] font-medium uppercase tracking-wider text-[var(--color-subtle-foreground)]">
            控制台模块
          </div>
          <button
            @click="switchTab('vpns')"
            :class="activeTab === 'vpns' ? 'nav-item-active' : 'nav-item'"
            class="w-full px-3 py-2.5 text-xs font-medium flex items-center justify-between cursor-pointer"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <rect x="3" y="4" width="18" height="6" rx="1.5" />
                <rect x="3" y="14" width="18" height="6" rx="1.5" />
                <path stroke-linecap="round" d="M7 7h.01M7 17h.01" />
              </svg>
              <span>VPN 环境节点</span>
            </span>
            <span class="font-mono-code text-[11px] px-1.5 py-0.5 rounded bg-[var(--color-card-subtle)] border border-[var(--color-border)]">{{ vpns.length }}</span>
          </button>

          <button
            @click="switchTab('users')"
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
            <span class="font-mono-code text-[11px] px-1.5 py-0.5 rounded bg-[var(--color-card-subtle)] border border-[var(--color-border)]">{{ users.length }}</span>
          </button>

          <button
            @click="switchTab('audits')"
            :class="activeTab === 'audits' ? 'nav-item-active' : 'nav-item'"
            class="w-full px-3 py-2.5 text-xs font-medium flex items-center justify-between cursor-pointer"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 12h6M9 16h6M7 4h10a2 2 0 012 2v14l-3-2-3 2-3-2-3 2V6a2 2 0 012-2z" />
              </svg>
              <span>审计日志</span>
            </span>
            <span class="font-mono-code text-[11px] px-1.5 py-0.5 rounded bg-[var(--color-card-subtle)] border border-[var(--color-border)]">{{ audits.length }}</span>
          </button>
        </nav>
      </div>

      <!-- 侧边栏底部账号区 -->
      <div class="pt-4 border-t border-[var(--color-border)] space-y-3">
        <div class="flex items-center gap-2.5 px-2">
          <div class="w-8 h-8 rounded-lg bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] text-[var(--color-primary-text)] flex items-center justify-center font-semibold text-xs shrink-0">
            {{ userInitial(currentUser) }}
          </div>
          <div class="min-w-0">
            <div class="text-xs font-medium text-[var(--color-foreground)] truncate">{{ currentUser.display_name || currentUser.username }}</div>
            <div class="text-[11px] font-mono-code text-[var(--color-muted-foreground)] truncate">{{ currentUser.username }}</div>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <button @click="refreshAll" class="btn-ghost py-1.5 text-xs cursor-pointer">刷新数据</button>
          <button @click="handleLogout" class="btn-danger-subtle py-1.5 text-xs cursor-pointer">退出登录</button>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <div class="flex-1 min-w-0 flex flex-col">
      <!-- Sticky 顶部上下文栏 -->
      <header class="sticky top-0 z-30 surface-header px-5 lg:px-8 py-3.5 flex items-center justify-between gap-4">
        <div class="flex items-center gap-3 min-w-0">
          <button
            @click="mobileNavOpen = true"
            aria-label="打开导航菜单"
            class="lg:hidden btn-ghost p-2 cursor-pointer shrink-0"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          </button>
          <div class="min-w-0">
            <h1 class="text-base font-semibold text-[var(--color-foreground)] truncate">{{ headerMeta.title }}</h1>
            <p class="hidden sm:block text-xs text-[var(--color-muted-foreground)] truncate">{{ headerMeta.desc }}</p>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <div class="hidden md:inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-[var(--color-accent-border)] bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] text-xs font-medium whitespace-nowrap">
            <span class="w-2 h-2 rounded-full status-dot-live"></span>
            <span class="font-mono-code">{{ onlineVPNCount }} / {{ vpns.length }}</span>
            <span>在线</span>
          </div>
          <button
            @click="refreshAll"
            title="刷新全部数据"
            aria-label="刷新全部数据"
            class="btn-ghost p-2 cursor-pointer"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5M5.6 15A7.5 7.5 0 0019 12M18.4 9A7.5 7.5 0 005 12" />
            </svg>
          </button>
          <button
            @click="toggleTheme"
            :aria-label="theme === 'dark' ? '切换为浅色模式' : '切换为深色模式'"
            class="btn-ghost p-2 cursor-pointer"
          >
            <svg v-if="theme === 'dark'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
              <circle cx="12" cy="12" r="4" />
              <path stroke-linecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
            </svg>
            <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
            </svg>
          </button>
        </div>
      </header>

      <main class="flex-1 px-5 lg:px-8 py-6">
        <div class="max-w-7xl mx-auto space-y-5">
          <!-- Bento KPI 状态带 -->
          <section aria-label="系统运行概览" class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
            <div class="surface-panel p-4 space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-[var(--color-muted-foreground)]">在线通道</span>
                <div class="w-8 h-8 rounded-lg bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] flex items-center justify-center">
                  <svg class="w-4 h-4 text-[var(--color-accent-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
                  </svg>
                </div>
              </div>
              <div>
                <div class="flex items-baseline gap-1.5">
                  <span class="text-2xl font-semibold font-mono-code text-[var(--color-accent-text)]">{{ onlineVPNCount }}</span>
                  <span class="text-xs font-mono-code text-[var(--color-muted-foreground)]">/ {{ vpns.length }}</span>
                </div>
                <div class="mt-2 h-1.5 rounded-full bg-[var(--color-card-subtle)] overflow-hidden">
                  <div class="h-full rounded-full bg-[var(--color-accent)] transition-all duration-300" :style="{ width: onlineVPWRatio + '%' }"></div>
                </div>
              </div>
            </div>

            <div class="surface-panel p-4 space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-[var(--color-muted-foreground)]">正常成员</span>
                <div class="w-8 h-8 rounded-lg bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] flex items-center justify-center">
                  <svg class="w-4 h-4 text-[var(--color-primary-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z" />
                  </svg>
                </div>
              </div>
              <div>
                <div class="flex items-baseline gap-1.5">
                  <span class="text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ activeUserCount }}</span>
                  <span class="text-xs font-mono-code text-[var(--color-muted-foreground)]">/ {{ users.length }}</span>
                </div>
                <div class="mt-2 h-1.5 rounded-full bg-[var(--color-card-subtle)] overflow-hidden">
                  <div class="h-full rounded-full bg-[var(--color-primary)] transition-all duration-300" :style="{ width: activeUserRatio + '%' }"></div>
                </div>
              </div>
            </div>

            <div class="surface-panel p-4 space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-[var(--color-muted-foreground)]">近期转发连接</span>
                <div class="w-8 h-8 rounded-lg bg-[var(--color-warning-subtle)] border border-[var(--color-warning-border)] flex items-center justify-center">
                  <svg class="w-4 h-4 text-[var(--color-warning-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4" />
                  </svg>
                </div>
              </div>
              <div>
                <div class="text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ dialEventCount }}</div>
                <div class="text-[11px] text-[var(--color-muted-foreground)] mt-1">最近 200 条审计记录中</div>
              </div>
            </div>

            <div class="surface-panel p-4 space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-[var(--color-muted-foreground)]">累计中转流量</span>
                <div class="w-8 h-8 rounded-lg bg-sky-500/10 border border-sky-500/25 flex items-center justify-center">
                  <svg class="w-4 h-4 text-sky-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M3 15a4 4 0 004 4h9a5 5 0 10-.1-9.999 5.002 5.002 0 10-9.78 2.096A4.001 4.001 0 003 15z" />
                  </svg>
                </div>
              </div>
              <div>
                <div class="text-2xl font-semibold font-mono-code text-[var(--color-foreground)]">{{ formatBytes(totalTrafficBytes) }}</div>
                <div class="text-[11px] text-[var(--color-muted-foreground)] mt-1">上下行合计字节统计</div>
              </div>
            </div>
          </section>

          <!-- 状态反馈条 -->
          <div
            v-if="toastMsg"
            role="status"
            class="px-4 py-2.5 rounded-lg bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] text-[var(--color-accent-text)] text-xs font-medium flex items-center gap-2"
          >
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
            </svg>
            <span>{{ toastMsg }}</span>
          </div>
          <div
            v-if="errorMsg"
            role="alert"
            class="px-4 py-2.5 rounded-lg bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs flex justify-between items-center gap-3"
          >
            <span>{{ errorMsg }}</span>
            <button @click="errorMsg = ''" class="underline shrink-0 cursor-pointer">关闭</button>
          </div>
          <div
            v-if="createdAgentToken"
            class="p-4 rounded-xl bg-[var(--color-warning-subtle)] border border-[var(--color-warning-border)] text-[var(--color-warning-text)] text-xs space-y-2.5"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold">外置 Agent Token（仅显示一次，请立即保存）</span>
              <button @click="createdAgentToken = ''" class="underline cursor-pointer">关闭提示</button>
            </div>
            <div class="flex items-center gap-2">
              <code class="flex-1 px-3 py-2 rounded-lg bg-[var(--color-background)] border border-[var(--color-border-strong)] font-mono-code text-[var(--color-warning-text)] select-all truncate">
                {{ createdAgentToken }}
              </code>
              <button @click="copyText(createdAgentToken, '已复制 Agent Token')" class="btn-primary px-3 py-2 text-xs shrink-0 cursor-pointer">
                复制
              </button>
            </div>
          </div>

          <!-- 视图 1：VPN 环境节点 -->
          <section v-if="activeTab === 'vpns'" class="space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="flex flex-wrap items-center gap-2.5 flex-1 min-w-[260px]">
                <div class="relative w-full max-w-xs">
                  <svg class="w-3.5 h-3.5 text-[var(--color-muted-foreground)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                    <circle cx="11" cy="11" r="7" />
                    <path stroke-linecap="round" d="M21 21l-4.35-4.35" />
                  </svg>
                  <input
                    v-model="vpnSearch"
                    type="search"
                    aria-label="搜索 VPN 环境"
                    placeholder="搜索名称、项目代号或协议..."
                    class="field-control w-full pl-9 pr-3 py-2 text-xs"
                  />
                </div>
                <div class="seg-track flex items-center gap-0.5 text-xs">
                  <button
                    @click="vpnStatusFilter = 'all'"
                    :class="vpnStatusFilter === 'all' ? 'seg-item-active' : 'seg-item'"
                    class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                  >
                    全部
                  </button>
                  <button
                    @click="vpnStatusFilter = 'connected'"
                    :class="vpnStatusFilter === 'connected' ? 'seg-item-active' : 'seg-item'"
                    class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                  >
                    已连接
                  </button>
                  <button
                    @click="vpnStatusFilter = 'stopped'"
                    :class="vpnStatusFilter === 'stopped' ? 'seg-item-active' : 'seg-item'"
                    class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                  >
                    已停止
                  </button>
                </div>
              </div>
              <button @click="showCreateVPN = true" class="btn-accent px-4 py-2 text-xs font-semibold flex items-center gap-1.5 whitespace-nowrap cursor-pointer">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" />
                </svg>
                <span>新增 VPN 环境</span>
              </button>
            </div>

            <div class="surface-panel overflow-x-auto">
              <table class="w-full text-left border-collapse">
                <thead class="bg-[var(--color-card-subtle)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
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
                    <td colspan="6" class="px-4 py-14 text-center text-[var(--color-muted-foreground)]">
                      暂无匹配的 VPN 环境，点击右上角「新增 VPN 环境」添加配置
                    </td>
                  </tr>
                  <tr v-for="node in filteredVPNs" :key="node.id" class="row-hover">
                    <td class="px-4 py-3.5 align-top">
                      <div class="flex items-start gap-3">
                        <div :class="driverBadgeTone(node.driver_type)" class="w-8 h-8 rounded-lg border flex items-center justify-center shrink-0 mt-0.5">
                          <svg v-if="node.driver_type === 'openconnect'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <circle cx="12" cy="12" r="8" />
                            <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
                          </svg>
                          <svg v-else-if="node.driver_type === 'external_agent'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
                            <path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4" />
                          </svg>
                          <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <rect x="4" y="5" width="16" height="14" rx="3" />
                            <path stroke-linecap="round" d="M8 12h8" />
                          </svg>
                        </div>
                        <div class="min-w-0">
                          <div class="font-semibold text-sm text-[var(--color-foreground)]">{{ node.name }}</div>
                          <div v-if="node.project_code" class="font-mono-code text-[11px] text-[var(--color-muted-foreground)] mt-0.5">
                            {{ node.project_code }}
                          </div>
                          <div v-if="node.last_error" class="text-[11px] text-[var(--color-destructive-text)] mt-1 max-w-xs truncate" :title="node.last_error">
                            {{ node.last_error }}
                          </div>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-3.5 align-top whitespace-nowrap">
                      <div class="font-medium text-[var(--color-foreground)]">{{ driverLabel(node.driver_type) }}</div>
                      <div class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5">
                        {{ node.runtime_mode === 'docker' ? 'Docker 隔离容器' : '外置虚拟机 Agent' }}
                      </div>
                    </td>
                    <td class="px-4 py-3.5 align-top whitespace-nowrap">
                      <span
                        :class="{
                          'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]': node.status === 'connected',
                          'bg-[var(--color-destructive-subtle)] text-[var(--color-destructive-text)] border-[var(--color-destructive-border)]': node.status === 'error',
                          'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]': node.status === 'stopped',
                        }"
                        class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-[11px] font-medium whitespace-nowrap"
                      >
                        <span
                          :class="node.status === 'connected' ? 'status-dot-live' : node.status === 'error' ? 'bg-[var(--color-destructive)]' : 'bg-[var(--color-subtle-foreground)]'"
                          class="w-1.5 h-1.5 rounded-full shrink-0"
                        ></span>
                        <span>{{ statusText(node.status) }}</span>
                      </span>
                    </td>
                    <td class="px-4 py-3.5 align-top">
                      <div class="flex flex-wrap gap-1.5 max-w-xs">
                        <span
                          v-for="rule in parseRulesList(node.route_rules_json)"
                          :key="rule"
                          class="px-2 py-0.5 rounded-md bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-[11px] text-[var(--color-foreground)] whitespace-nowrap"
                        >
                          {{ rule }}
                        </span>
                        <span v-if="parseRulesList(node.route_rules_json).length === 0" class="text-[var(--color-subtle-foreground)]">
                          未配置
                        </span>
                      </div>
                    </td>
                    <td class="px-4 py-3.5 align-top font-mono-code whitespace-nowrap">
                      <button
                        v-if="node.internal_proxy_addr"
                        @click="copyText(node.internal_proxy_addr, '已复制内部出口地址')"
                        title="点击复制内部出口地址"
                        class="text-[var(--color-muted-foreground)] hover:text-[var(--color-primary-text)] cursor-pointer transition-colors"
                      >
                        {{ node.internal_proxy_addr }}
                      </button>
                      <span v-else class="text-[var(--color-subtle-foreground)]">等待上报</span>
                    </td>
                    <td class="px-4 py-3.5 align-top text-right whitespace-nowrap space-x-1.5">
                      <button
                        @click="toggleVPN(node)"
                        :class="node.status === 'connected' ? 'btn-ghost' : 'btn-primary'"
                        class="px-2.5 py-1.5 text-xs font-medium cursor-pointer"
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
              <div class="relative w-full max-w-xs">
                <svg class="w-3.5 h-3.5 text-[var(--color-muted-foreground)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                  <circle cx="11" cy="11" r="7" />
                  <path stroke-linecap="round" d="M21 21l-4.35-4.35" />
                </svg>
                <input
                  v-model="userSearch"
                  type="search"
                  aria-label="搜索成员账号"
                  placeholder="搜索用户名或姓名..."
                  class="field-control w-full pl-9 pr-3 py-2 text-xs"
                />
              </div>
              <button @click="showCreateUser = true" class="btn-accent px-4 py-2 text-xs font-semibold flex items-center gap-1.5 whitespace-nowrap cursor-pointer">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" />
                </svg>
                <span>新增成员</span>
              </button>
            </div>

            <div class="surface-panel overflow-x-auto">
              <table class="w-full text-left border-collapse">
                <thead class="bg-[var(--color-card-subtle)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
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
                      <div class="flex items-center gap-3">
                        <div class="w-8 h-8 rounded-lg bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] text-[var(--color-primary-text)] flex items-center justify-center font-semibold text-xs shrink-0">
                          {{ userInitial(u) }}
                        </div>
                        <div class="min-w-0">
                          <div class="font-medium text-sm text-[var(--color-foreground)]">{{ u.display_name || u.username }}</div>
                          <div class="font-mono-code text-[11px] text-[var(--color-muted-foreground)]">{{ u.username }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-3.5 whitespace-nowrap">
                      <span
                        :class="u.role === 'admin' ? 'bg-[var(--color-primary-subtle)] text-[var(--color-primary-text)] border-[var(--color-primary-border)]' : 'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]'"
                        class="inline-block px-2 py-0.5 rounded-md border text-[11px] font-medium whitespace-nowrap"
                      >
                        {{ u.role === 'admin' ? '管理员' : '普通成员' }}
                      </span>
                    </td>
                    <td class="px-4 py-3.5 whitespace-nowrap">
                      <span
                        :class="
                          u.status === 'active'
                            ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                            : 'bg-[var(--color-destructive-subtle)] text-[var(--color-destructive-text)] border-[var(--color-destructive-border)]'
                        "
                        class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-[11px] font-medium whitespace-nowrap"
                      >
                        <span :class="u.status === 'active' ? 'bg-[var(--color-accent)]' : 'bg-[var(--color-destructive)]'" class="w-1.5 h-1.5 rounded-full"></span>
                        <span>{{ u.status === 'active' ? '正常' : '已禁用' }}</span>
                      </span>
                    </td>
                    <td class="px-4 py-3.5 font-mono-code text-[var(--color-foreground)] whitespace-nowrap">
                      {{ u.role === 'admin' ? '全部环境' : `${u.vpn_node_ids?.length || 0} 个` }}
                    </td>
                    <td class="px-4 py-3.5 text-right whitespace-nowrap space-x-1.5">
                      <button
                        v-if="u.role !== 'admin'"
                        @click="openPermModal(u)"
                        class="btn-primary px-2.5 py-1.5 text-xs font-medium cursor-pointer"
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
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="seg-track flex items-center gap-0.5 text-xs">
                <button
                  @click="auditEventFilter = 'all'"
                  :class="auditEventFilter === 'all' ? 'seg-item-active' : 'seg-item'"
                  class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                >
                  全部事件
                </button>
                <button
                  @click="auditEventFilter = 'dial'"
                  :class="auditEventFilter === 'dial' ? 'seg-item-active' : 'seg-item'"
                  class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                >
                  代理转发
                </button>
                <button
                  @click="auditEventFilter = 'login'"
                  :class="auditEventFilter === 'login' ? 'seg-item-active' : 'seg-item'"
                  class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                >
                  账号登录
                </button>
                <button
                  @click="auditEventFilter = 'admin_change'"
                  :class="auditEventFilter === 'admin_change' ? 'seg-item-active' : 'seg-item'"
                  class="px-3 py-1 text-xs whitespace-nowrap cursor-pointer"
                >
                  权限变更
                </button>
              </div>
              <span class="text-xs text-[var(--color-muted-foreground)] font-mono-code">最近 200 条记录</span>
            </div>

            <div class="surface-panel overflow-x-auto">
              <table class="w-full text-left border-collapse text-xs">
                <thead class="bg-[var(--color-card-subtle)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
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
                  <tr v-if="filteredAudits.length === 0">
                    <td colspan="7" class="px-4 py-12 text-center text-[var(--color-muted-foreground)]">
                      暂无符合条件的审计日志
                    </td>
                  </tr>
                  <tr v-for="a in filteredAudits" :key="a.id" class="row-hover">
                    <td class="px-4 py-2.5 whitespace-nowrap font-mono-code text-[var(--color-muted-foreground)]">
                      {{ new Date(a.created_at).toLocaleString() }}
                    </td>
                    <td class="px-4 py-2.5 font-medium text-[var(--color-foreground)] whitespace-nowrap">{{ a.username }}</td>
                    <td class="px-4 py-2.5 whitespace-nowrap">
                      <span :class="auditBadgeClass(a.event_type)" class="inline-block px-2 py-0.5 rounded-md border font-mono-code text-[11px] font-medium whitespace-nowrap">
                        {{ a.event_type }}
                      </span>
                    </td>
                    <td class="px-4 py-2.5 whitespace-nowrap">{{ a.vpn_name || '-' }}</td>
                    <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">{{ a.target_addr || '-' }}</td>
                    <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">{{ formatBytes(a.bytes_up) }} / {{ formatBytes(a.bytes_down) }}</td>
                    <td class="px-4 py-2.5 font-mono-code text-[var(--color-muted-foreground)] whitespace-nowrap">{{ a.client_ip }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </main>
    </div>

    <!-- 弹窗：新增 VPN 环境 -->
    <div v-if="showCreateVPN" @click.self="showCreateVPN = false" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-vpn-title" class="w-full max-w-xl surface-dialog p-6 space-y-5 max-h-[90vh] overflow-y-auto">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 id="dlg-vpn-title" class="text-base font-semibold text-[var(--color-foreground)]">新增 VPN 环境</h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">敏感配置入库前将自动使用 AES-256-GCM 加密</p>
          </div>
          <button @click="showCreateVPN = false" aria-label="关闭弹窗" class="btn-ghost p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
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
            <p v-if="vpnForm.runtime_mode === 'external'" class="px-3 py-2 rounded-lg bg-[var(--color-warning-subtle)] border border-[var(--color-warning-border)] text-[var(--color-warning-text)] leading-relaxed">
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
    <div v-if="showCreateUser" @click.self="showCreateUser = false" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-user-title" class="w-full max-w-md surface-dialog p-6 space-y-4">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 id="dlg-user-title" class="text-base font-semibold text-[var(--color-foreground)]">新增成员账号</h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">创建后可在列表点击「分配 VPN」授权项目环境</p>
          </div>
          <button @click="showCreateUser = false" aria-label="关闭弹窗" class="btn-ghost p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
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
    <div v-if="permModalUser" @click.self="permModalUser = null" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" aria-labelledby="dlg-perm-title" class="w-full max-w-md surface-dialog p-6 space-y-4">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 id="dlg-perm-title" class="text-base font-semibold text-[var(--color-foreground)]">
              分配权限：{{ permModalUser.display_name || permModalUser.username }}
            </h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">取消勾选后网关将立即断开该成员的活跃隧道</p>
          </div>
          <button @click="permModalUser = null" aria-label="关闭弹窗" class="btn-ghost p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
        <div class="divide-y divide-[var(--color-border)] max-h-72 overflow-y-auto border border-[var(--color-border)] rounded-xl">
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
            <span class="text-[11px] text-[var(--color-muted-foreground)] shrink-0 whitespace-nowrap">{{ statusText(node.status) }}</span>
          </label>
        </div>
        <div class="flex justify-end gap-2 pt-3 border-t border-[var(--color-border)]">
          <button @click="permModalUser = null" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
          <button @click="savePermissions" class="btn-accent px-4 py-2 text-xs font-semibold cursor-pointer">保存并生效</button>
        </div>
      </div>
    </div>

    <!-- 弹窗：容器日志 -->
    <div v-if="showLogModal" @click.self="showLogModal = false" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-3xl surface-dialog p-6 space-y-3">
        <div class="flex justify-between items-center pb-3 border-b border-[var(--color-border)] gap-3">
          <h2 class="text-base font-semibold text-[var(--color-foreground)] truncate">{{ logModalTitle }}</h2>
          <div class="flex items-center gap-2 shrink-0">
            <button @click="copyLogContent" class="btn-primary px-3 py-1.5 text-xs font-medium cursor-pointer">
              {{ logCopied ? '已复制' : '复制日志' }}
            </button>
            <button @click="showLogModal = false" aria-label="关闭日志弹窗" class="btn-ghost p-1.5 cursor-pointer">
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>
        <pre class="p-4 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] text-xs text-[var(--color-foreground)] font-mono-code max-h-[65vh] overflow-auto whitespace-pre-wrap leading-relaxed">{{ logModalContent }}</pre>
      </div>
    </div>
  </div>
</template>
