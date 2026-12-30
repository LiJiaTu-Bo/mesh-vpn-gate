<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { invoke } from '@tauri-apps/api/core'

interface VPNNode {
  id: number
  name: string
  project_code: string
  driver_type: string
  runtime_mode: string
  route_rules_json: string
  status: string
}

interface SessionState {
  serverUrl: string
  jwt: string
  sessionToken: string
  username: string
  displayName: string
  syncedAt: string
}

interface SavedGateway {
  name: string
  url: string
  lastSync: string
}

const isTauri = computed(() => typeof window !== 'undefined' && '__TAURI_INTERNALS__' in window)

// 默认浅色 macOS 风格，支持一键切换深色
const theme = ref<'light' | 'dark'>(
  localStorage.getItem('vpn_desktop_theme') === 'dark' ? 'dark' : 'light'
)
const activeView = ref<'overview' | 'access'>('access')
const overviewLayout = ref<'grid' | 'list'>('grid')
const accessMethod = ref<'builtin' | 'clash'>('clash')

const session = ref<SessionState | null>(null)
const savedGateways = ref<SavedGateway[]>([])
const vpns = ref<VPNNode[]>([])
const searchQuery = ref('')
const statusFilter = ref<'all' | 'connected' | 'stopped'>('all')
const selectedNodeIds = ref<number[]>([])
const tunnelMode = ref<'proxy' | 'tun'>('proxy')
const localPort = ref(17890)
const connected = ref(false)
const busy = ref(false)
const toastMsg = ref('')
const errorMsg = ref('')
const copiedShell = ref(false)

// 详情弹窗与 Clash 弹窗
const detailNode = ref<VPNNode | null>(null)
const showClashModal = ref(false)
const clashTab = ref<'verge' | 'yaml'>('verge')
const clashVergeScript = ref('')
const clashYamlSnippet = ref('')
const clashCopied = ref(false)
const showGuideModal = ref(false)

const loginForm = reactive({
  serverUrl: localStorage.getItem('vpn_desktop_server') || 'http://10.233.106.183:8080',
  username: '',
  password: '',
})

const onlineCount = computed(() => vpns.value.filter((v) => v.status === 'connected').length)

const serverHost = computed(() => {
  if (!session.value) return ''
  return session.value.serverUrl.replace(/^https?:\/\//, '').replace(/:\d+.*$/, '')
})

const filteredVPNs = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return vpns.value.filter((n) => {
    const okStatus = statusFilter.value === 'all' || n.status === statusFilter.value
    const okQuery =
      !q ||
      n.name.toLowerCase().includes(q) ||
      (n.project_code || '').toLowerCase().includes(q) ||
      n.driver_type.toLowerCase().includes(q)
    return okStatus && okQuery
  })
})

function applyTheme(next: 'light' | 'dark') {
  theme.value = next
  document.documentElement.dataset.theme = next
  localStorage.setItem('vpn_desktop_theme', next)
}

function toggleTheme() {
  applyTheme(theme.value === 'light' ? 'dark' : 'light')
}

function notify(msg: string) {
  toastMsg.value = msg
  setTimeout(() => {
    if (toastMsg.value === msg) toastMsg.value = ''
  }, 3000)
}

function formatNowShort(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function saveGatewayHistory(url: string) {
  const clean = url.replace(/\/+$/, '')
  const now = formatNowShort()
  const list = savedGateways.value.filter((g) => g.url !== clean)
  list.unshift({ name: '公司 VPN 网关', url: clean, lastSync: now })
  savedGateways.value = list.slice(0, 5)
  localStorage.setItem('vpn_desktop_gateways', JSON.stringify(savedGateways.value))
}

async function apiFetch<T>(path: string, init: RequestInit = {}, overrideServer?: string): Promise<T> {
  const base = (overrideServer || session.value?.serverUrl || loginForm.serverUrl).replace(/\/+$/, '')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string>),
  }
  if (session.value?.jwt) {
    headers['Authorization'] = `Bearer ${session.value.jwt}`
  }
  const res = await fetch(`${base}/api/v1${path}`, { ...init, headers })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `请求失败 (${res.status})`)
  }
  return data as T
}

async function handleLogin() {
  errorMsg.value = ''
  busy.value = true
  try {
    const platform = navigator.userAgent.includes('Mac') ? 'macos' : 'windows'
    const res = await apiFetch<{
      jwt: string
      session_token: string
      user: { username: string; display_name: string }
    }>(
      '/auth/login',
      {
        method: 'POST',
        body: JSON.stringify({
          username: loginForm.username,
          password: loginForm.password,
          device_name: `${platform}-desktop`,
          platform,
        }),
      },
      loginForm.serverUrl
    )

    const cleanUrl = loginForm.serverUrl.replace(/\/+$/, '')
    const next: SessionState = {
      serverUrl: cleanUrl,
      jwt: res.jwt,
      sessionToken: res.session_token,
      username: res.user.username,
      displayName: res.user.display_name || res.user.username,
      syncedAt: formatNowShort(),
    }
    session.value = next
    localStorage.setItem('vpn_desktop_server', cleanUrl)
    localStorage.setItem('vpn_desktop_session', JSON.stringify(next))
    saveGatewayHistory(cleanUrl)
    await loadMyVPNs()
  } catch (err: any) {
    errorMsg.value = err.message || '登录失败'
  } finally {
    busy.value = false
  }
}

async function loadMyVPNs(showToast = false) {
  if (!session.value) return
  errorMsg.value = ''
  try {
    const res = await apiFetch<{ items: VPNNode[] }>('/me/vpns')
    vpns.value = res.items || []
    session.value.syncedAt = formatNowShort()
    localStorage.setItem('vpn_desktop_session', JSON.stringify(session.value))
    saveGatewayHistory(session.value.serverUrl)
    if (selectedNodeIds.value.length === 0) {
      selectedNodeIds.value = vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)
    }
    if (showToast) notify('已同步最新网关与环境状态')
  } catch (err: any) {
    errorMsg.value = err.message
  }
}

function toggleNodeSelection(node: VPNNode) {
  if (connected.value || node.status !== 'connected') return
  const idx = selectedNodeIds.value.indexOf(node.id)
  if (idx >= 0) {
    selectedNodeIds.value.splice(idx, 1)
  } else {
    selectedNodeIds.value.push(node.id)
  }
}

async function toggleConnect() {
  if (!session.value) return
  errorMsg.value = ''
  busy.value = true
  try {
    if (connected.value) {
      if (isTauri.value) {
        await invoke('stop_tunnel')
      }
      connected.value = false
      notify('已断开内置内核连接，系统网络已恢复')
      return
    }

    const targetIds =
      selectedNodeIds.value.length > 0
        ? selectedNodeIds.value
        : vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)
    if (targetIds.length === 0) {
      throw new Error('当前没有可用的在线 VPN 环境')
    }
    selectedNodeIds.value = targetIds

    const res = await apiFetch<{ config: Record<string, unknown>; matched_nodes: number }>(
      '/me/singbox-config',
      {
        method: 'POST',
        body: JSON.stringify({
          vpn_node_ids: targetIds,
          mode: tunnelMode.value,
          local_port: localPort.value,
          session_token: session.value.sessionToken,
        }),
      }
    )

    const configJSON = JSON.stringify(res.config, null, 2)
    if (isTauri.value) {
      await invoke('start_tunnel', {
        configJson: configJSON,
        mode: tunnelMode.value,
        localPort: localPort.value,
      })
    }
    connected.value = true
    accessMethod.value = 'builtin'
    notify(`已连接 ${res.matched_nodes} 个项目环境`)
  } catch (err: any) {
    errorMsg.value = err.message || '连接失败'
  } finally {
    busy.value = false
  }
}

async function openClashExport(singleNodeId?: number) {
  if (!session.value) return
  errorMsg.value = ''
  const targetIds = singleNodeId
    ? [singleNodeId]
    : selectedNodeIds.value.length > 0
      ? selectedNodeIds.value
      : vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)

  if (targetIds.length === 0) {
    errorMsg.value = '暂无在线的 VPN 环境可供同步导出'
    return
  }

  busy.value = true
  try {
    const res = await apiFetch<{
      verge_script: string
      yaml_snippet: string
      matched_nodes: number
    }>('/me/clash-config', {
      method: 'POST',
      body: JSON.stringify({
        vpn_node_ids: targetIds,
        session_token: session.value.sessionToken,
      }),
    })
    clashVergeScript.value = res.verge_script
    clashYamlSnippet.value = res.yaml_snippet
    showClashModal.value = true
  } catch (err: any) {
    errorMsg.value = err.message || '获取 Clash 配置失败（请确认服务端已更新）'
  } finally {
    busy.value = false
  }
}

function copyClashContent() {
  const text = clashTab.value === 'verge' ? clashVergeScript.value : clashYamlSnippet.value
  navigator.clipboard?.writeText(text)
  clashCopied.value = true
  notify('已复制 Clash 配置，可直接粘贴至 Clash Verge 全局扩展脚本')
  setTimeout(() => (clashCopied.value = false), 2000)
}

function copyShellProxy() {
  const cmd = `export http_proxy=http://127.0.0.1:${localPort.value} https_proxy=http://127.0.0.1:${localPort.value}`
  navigator.clipboard?.writeText(cmd)
  copiedShell.value = true
  setTimeout(() => (copiedShell.value = false), 2000)
}

async function handleLogout() {
  if (connected.value) {
    await toggleConnect()
  }
  try {
    await apiFetch('/auth/logout', { method: 'POST' })
  } catch {
    // ignore
  }
  localStorage.removeItem('vpn_desktop_session')
  session.value = null
  vpns.value = []
}

function switchGateway(url: string) {
  loginForm.serverUrl = url
  if (session.value && session.value.serverUrl !== url) {
    handleLogout()
  }
}

function parseRules(jsonStr: string): string[] {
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
    openconnect: 'Cisco / OpenConnect',
    fortivpn: 'FortiVPN',
    easyconnect: 'EasyConnect',
    external_agent: 'aTrust / 外置 Agent',
  }
  return map[driver] || driver
}

onMounted(async () => {
  applyTheme(theme.value)
  try {
    const gws = localStorage.getItem('vpn_desktop_gateways')
    if (gws) savedGateways.value = JSON.parse(gws)
  } catch {
    // ignore
  }

  const saved = localStorage.getItem('vpn_desktop_session')
  if (saved) {
    try {
      session.value = JSON.parse(saved)
      await loadMyVPNs()
    } catch {
      localStorage.removeItem('vpn_desktop_session')
    }
  }
  if (isTauri.value) {
    try {
      connected.value = await invoke<boolean>('tunnel_status')
      if (connected.value) accessMethod.value = 'builtin'
    } catch {
      // ignore
    }
  }
})
</script>

<template>
  <!-- 登录页：清爽 macOS 风格 -->
  <div v-if="!session" class="min-h-screen flex items-center justify-center p-8 relative">
    <button
      @click="toggleTheme"
      class="btn-soft fixed top-5 right-5 px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
    >
      <span>{{ theme === 'light' ? '深色模式' : '浅色模式' }}</span>
    </button>

    <div class="w-full max-w-[400px] mac-card p-8 space-y-6">
      <div class="flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-[var(--color-primary)] flex items-center justify-center shrink-0">
          <svg class="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
          </svg>
        </div>
        <div>
          <h1 class="text-base font-semibold text-[var(--color-foreground)]">VPN-MANAGE Gateway</h1>
          <p class="text-xs text-[var(--color-muted-foreground)]">统一接入公司多项目安全中转网关</p>
        </div>
      </div>

      <div
        v-if="errorMsg"
        role="alert"
        class="px-3.5 py-2.5 rounded-lg bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs"
      >
        {{ errorMsg }}
      </div>

      <form @submit.prevent="handleLogin" class="space-y-4">
        <div>
          <label for="gw-url" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">中转网关地址</label>
          <input
            id="gw-url"
            v-model="loginForm.serverUrl"
            required
            placeholder="http://10.233.106.183:8080"
            class="mac-input w-full px-3 py-2 text-xs font-mono-code"
          />
        </div>
        <div>
          <label for="gw-user" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">成员账号</label>
          <input
            id="gw-user"
            v-model="loginForm.username"
            required
            autocomplete="username"
            placeholder="输入账号"
            class="mac-input w-full px-3 py-2 text-sm"
          />
        </div>
        <div>
          <label for="gw-pass" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">登录密码</label>
          <input
            id="gw-pass"
            v-model="loginForm.password"
            type="password"
            required
            autocomplete="current-password"
            placeholder="输入密码"
            class="mac-input w-full px-3 py-2 text-sm"
          />
        </div>
        <button
          type="submit"
          :disabled="busy"
          class="btn-navy w-full py-2.5 text-sm font-medium cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '正在连接网关...' : '登录网关' }}
        </button>
      </form>
    </div>
  </div>

  <!-- 主工作台：macOS 宽屏双栏布局 -->
  <div v-else class="min-h-screen flex">
    <!-- 左侧栏 (248px) -->
    <aside class="w-[248px] shrink-0 mac-sidebar p-4 flex flex-col justify-between gap-4 sticky top-0 h-screen">
      <div class="space-y-4">
        <!-- 品牌标识 -->
        <div class="flex items-center gap-2.5 px-1.5 pt-1">
          <div class="w-8 h-8 rounded-lg bg-[var(--color-primary)] flex items-center justify-center shrink-0">
            <svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.1" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
            </svg>
          </div>
          <span class="font-semibold text-sm text-[var(--color-foreground)] truncate">VPN-MANAGE</span>
        </div>

        <!-- 公司 VPN 快捷状态卡 -->
        <div class="mac-card p-3.5 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <div class="w-7 h-7 rounded-lg bg-[var(--color-sidebar)] border border-[var(--color-border)] flex items-center justify-center">
                <svg class="w-3.5 h-3.5 text-[var(--color-primary)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
                </svg>
              </div>
              <span class="font-semibold text-sm text-[var(--color-foreground)]">公司 VPN</span>
            </div>
            <button @click="activeView = 'access'" class="text-[11px] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer">
              设置
            </button>
          </div>

          <div class="space-y-0.5 text-xs">
            <div :class="connected ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-muted-foreground)]'">
              {{ connected ? '已连接' : accessMethod === 'clash' ? '外部 Clash 接入模式' : '未连接' }}
            </div>
            <div class="text-[11px] text-[var(--color-muted-foreground)] font-mono-code truncate">
              {{ connected ? `sing-box (${tunnelMode === 'tun' ? 'TUN' : `:${localPort}`})` : `用户 ${session.displayName}` }}
            </div>
          </div>

          <button
            @click="toggleConnect"
            :disabled="busy"
            :class="connected ? 'btn-soft' : 'btn-navy'"
            class="w-full py-2 text-xs font-medium cursor-pointer disabled:opacity-50"
          >
            {{ busy ? '处理中...' : connected ? '断开连接' : '一键连接内核' }}
          </button>
        </div>

        <!-- 已保存网关列表 -->
        <div class="space-y-2 pt-1">
          <div class="flex items-center justify-between px-1.5 text-[11px] text-[var(--color-muted-foreground)]">
            <span>已保存网关 {{ savedGateways.length || 1 }}</span>
            <div class="flex items-center gap-2">
              <button @click="loadMyVPNs(true)" title="刷新网关" class="hover:text-[var(--color-foreground)] cursor-pointer">刷新</button>
              <button @click="handleLogout" title="切换或新增网关" class="hover:text-[var(--color-foreground)] cursor-pointer">切换</button>
            </div>
          </div>

          <div
            v-for="gw in savedGateways"
            :key="gw.url"
            @click="switchGateway(gw.url)"
            :class="gw.url === session.serverUrl ? 'bg-[var(--color-card)] border-[var(--color-border-strong)] shadow-sm' : 'border-transparent hover:bg-[var(--color-card-hover)]'"
            class="p-2.5 rounded-xl border flex items-center gap-2.5 cursor-pointer transition-colors"
          >
            <div class="w-8 h-8 rounded-lg bg-[var(--color-primary)] flex items-center justify-center shrink-0">
              <svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 7h16M4 12h16M4 17h10" />
              </svg>
            </div>
            <div class="min-w-0 flex-1">
              <div class="text-xs font-semibold text-[var(--color-foreground)] truncate">{{ gw.name }}</div>
              <div class="text-[11px] font-mono-code text-[var(--color-muted-foreground)] truncate">
                {{ gw.url.replace(/^https?:\/\//, '') }}
              </div>
              <div class="text-[10px] text-[var(--color-subtle-foreground)]">
                上次同步 {{ gw.lastSync }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部主视图导航 -->
      <nav aria-label="工作台视图" class="pt-3 border-t border-[var(--color-border)] space-y-1">
        <button
          @click="activeView = 'overview'"
          :class="activeView === 'overview' ? 'nav-pill-active' : 'nav-pill'"
          class="w-full px-3 py-2 text-xs flex items-center gap-2.5 cursor-pointer"
        >
          <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="6" cy="12" r="2.5" />
            <circle cx="18" cy="6" r="2.5" />
            <circle cx="18" cy="18" r="2.5" />
            <path stroke-linecap="round" d="M8.3 10.8L15.7 7.2M8.3 13.2L15.7 16.8" />
          </svg>
          <span>环境总览</span>
        </button>

        <button
          @click="activeView = 'access'"
          :class="activeView === 'access' ? 'nav-pill-active' : 'nav-pill'"
          class="w-full px-3 py-2 text-xs flex items-center gap-2.5 cursor-pointer"
        >
          <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 007.54.54l2-2a5 5 0 00-7.07-7.07l-1.72 1.71" />
            <path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 00-7.54-.54l-2 2a5 5 0 007.07 7.07l1.71-1.71" />
          </svg>
          <span>网络接入</span>
        </button>
      </nav>
    </aside>

    <!-- 右侧主工作区 -->
    <main class="flex-1 min-w-0 flex flex-col">
      <!-- 顶部网关头部 + 三段链路状态拓扑条 -->
      <header class="bg-[var(--color-card)] border-b border-[var(--color-border)] px-7 py-4 space-y-3.5">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="text-lg font-semibold text-[var(--color-foreground)]">公司 VPN 网关</h1>
            <div class="text-xs font-mono-code text-[var(--color-muted-foreground)] mt-0.5 truncate">
              {{ session.serverUrl }}
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button @click="loadMyVPNs(true)" class="btn-soft px-3 py-1.5 text-xs font-medium flex items-center gap-1.5 cursor-pointer">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5M5.6 15A7.5 7.5 0 0019 12M18.4 9A7.5 7.5 0 005 12" />
              </svg>
              <span>刷新状态</span>
            </button>
            <button @click="toggleTheme" class="btn-soft px-3 py-1.5 text-xs cursor-pointer">
              {{ theme === 'light' ? '深色' : '浅色' }}
            </button>
            <button @click="handleLogout" class="btn-danger-soft px-3 py-1.5 text-xs cursor-pointer">
              退出
            </button>
          </div>
        </div>

        <!-- 三段式链路状态拓扑条 -->
        <div class="grid grid-cols-[auto_1fr_auto_1fr_auto] items-center gap-3 pt-1">
          <div>
            <div class="text-xs font-medium text-[var(--color-foreground)]">中转主机</div>
            <div class="text-xs font-mono-code text-[var(--color-muted-foreground)]">{{ serverHost }}</div>
          </div>
          <div class="topo-line"></div>
          <div>
            <div class="text-xs font-medium text-[var(--color-foreground)]">接入通道</div>
            <div
              :class="connected ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-muted-foreground)]'"
              class="text-xs"
            >
              {{ connected ? `sing-box 已连接` : accessMethod === 'clash' ? 'Clash 外部接管' : '待连接' }}
            </div>
          </div>
          <div class="topo-line"></div>
          <div>
            <div class="text-xs font-medium text-[var(--color-foreground)]">环境节点</div>
            <div class="text-xs font-medium text-[var(--color-accent-text)]">{{ onlineCount }} 正常 / {{ vpns.length }} 总计</div>
          </div>
        </div>
      </header>

      <!-- 主内容容器 -->
      <div class="flex-1 p-7 space-y-5 overflow-y-auto">
        <div
          v-if="toastMsg"
          role="status"
          class="px-4 py-2.5 rounded-xl bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] text-[var(--color-accent-text)] text-xs font-medium"
        >
          {{ toastMsg }}
        </div>
        <div
          v-if="errorMsg"
          role="alert"
          class="px-4 py-2.5 rounded-xl bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs flex justify-between items-center"
        >
          <span>{{ errorMsg }}</span>
          <button @click="errorMsg = ''" class="underline cursor-pointer">关闭</button>
        </div>

        <!-- 视图一：环境总览（带点阵画布） -->
        <section v-if="activeView === 'overview'" class="dot-canvas p-6 min-h-[460px] flex flex-col gap-5">
          <div class="flex items-center justify-between">
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">环境连接</h2>
            <div class="seg-track flex items-center gap-0.5 text-xs">
              <button
                @click="overviewLayout = 'grid'"
                :class="overviewLayout === 'grid' ? 'seg-item-active' : 'seg-item'"
                class="px-2.5 py-1 text-xs cursor-pointer"
              >
                卡片
              </button>
              <button
                @click="overviewLayout = 'list'"
                :class="overviewLayout === 'list' ? 'seg-item-active' : 'seg-item'"
                class="px-2.5 py-1 text-xs cursor-pointer"
              >
                列表
              </button>
            </div>
          </div>

          <div v-if="vpns.length === 0" class="flex-1 flex items-center justify-center text-xs text-[var(--color-muted-foreground)]">
            暂未分配任何 VPN 环境，请联系管理员在 Web 后台授权
          </div>

          <div
            v-else
            :class="overviewLayout === 'grid' ? 'grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3.5' : 'space-y-2.5'"
          >
            <div
              v-for="node in vpns"
              :key="node.id"
              @click="detailNode = node"
              class="mac-subcard p-4 flex items-center justify-between gap-3 cursor-pointer"
            >
              <div class="flex items-center gap-3 min-w-0">
                <!-- 协议专属图标 -->
                <div class="w-9 h-9 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] flex items-center justify-center shrink-0">
                  <svg v-if="node.driver_type === 'openconnect'" class="w-5 h-5 text-sky-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                    <circle cx="12" cy="12" r="8" />
                    <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
                  </svg>
                  <svg v-else-if="node.driver_type === 'external_agent'" class="w-5 h-5 text-emerald-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
                    <path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4" />
                  </svg>
                  <svg v-else-if="node.driver_type === 'easyconnect'" class="w-5 h-5 text-teal-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M6 8h10l-4 4h6l-6 5" />
                  </svg>
                  <svg v-else class="w-5 h-5 text-indigo-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                    <rect x="4" y="5" width="16" height="14" rx="3" />
                    <path stroke-linecap="round" d="M8 12h8" />
                  </svg>
                </div>

                <div class="min-w-0">
                  <div class="font-semibold text-sm text-[var(--color-foreground)] truncate">{{ node.name }}</div>
                  <div class="text-xs text-[var(--color-muted-foreground)] mt-0.5">
                    {{ node.status === 'connected' ? '运行中' : '已停止' }}
                  </div>
                </div>
              </div>

              <span
                :class="
                  node.status === 'connected'
                    ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                    : 'bg-[var(--color-sidebar)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]'
                "
                class="px-2 py-0.5 rounded-md border text-[11px] font-medium shrink-0"
              >
                {{ parseRules(node.route_rules_json).length }} 规则
              </span>
            </div>
          </div>
        </section>

        <!-- 视图二：网络接入 -->
        <section v-if="activeView === 'access'" class="space-y-5">
          <div class="flex items-center justify-between">
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">网络接入</h2>
            <button
              @click="showGuideModal = true"
              class="text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer"
            >
              接入引导
            </button>
          </div>

          <!-- 接入方式切换白卡片 -->
          <div class="mac-card divide-y divide-[var(--color-border)]">
            <div class="px-5 py-3.5 flex items-center gap-4">
              <span class="text-xs text-[var(--color-muted-foreground)] shrink-0">接入方式</span>
              <div class="seg-track flex items-center gap-1 text-xs">
                <button
                  @click="accessMethod = 'builtin'"
                  :class="accessMethod === 'builtin' ? 'seg-item-active' : 'seg-item'"
                  class="px-3.5 py-1.5 text-xs cursor-pointer"
                >
                  内置内核接入 (sing-box)
                </button>
                <button
                  @click="accessMethod = 'clash'"
                  :class="accessMethod === 'clash' ? 'seg-item-active' : 'seg-item'"
                  class="px-3.5 py-1.5 text-xs cursor-pointer"
                >
                  外部客户端 (Clash Verge Rev)
                </button>
              </div>
            </div>

            <!-- 外部 Clash 客户端条 -->
            <div v-if="accessMethod === 'clash'" class="px-5 py-4 flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-8 h-8 rounded-lg bg-[var(--color-sidebar)] border border-[var(--color-border)] flex items-center justify-center">
                  <svg class="w-4 h-4 text-[var(--color-primary)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 007.54.54l2-2a5 5 0 00-7.07-7.07l-1.72 1.71" />
                    <path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 00-7.54-.54l-2 2a5 5 0 007.07 7.07l1.71-1.71" />
                  </svg>
                </div>
                <div>
                  <div class="flex items-center gap-2.5">
                    <span class="font-semibold text-sm text-[var(--color-foreground)]">Clash Verge Rev / ClashX</span>
                    <span class="text-xs font-medium text-[var(--color-accent-text)]">与 Clash TUN 完美共存</span>
                  </div>
                  <div class="text-xs text-[var(--color-muted-foreground)] mt-0.5">
                    导出扩展脚本粘贴至 Clash，无需开启本软件系统代理，避免冲突
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-2">
                <button @click="loadMyVPNs(true)" class="btn-soft px-3 py-1.5 text-xs cursor-pointer">重新检测</button>
                <button @click="openClashExport()" :disabled="busy" class="btn-soft px-3 py-1.5 text-xs font-medium cursor-pointer">
                  查看 Clash 配置
                </button>
              </div>
            </div>

            <!-- 内置 sing-box 内核条 -->
            <div v-else class="px-5 py-4 flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-4">
                <div class="seg-track flex items-center gap-0.5 text-xs">
                  <button
                    @click="tunnelMode = 'proxy'"
                    :disabled="connected"
                    :class="tunnelMode === 'proxy' ? 'seg-item-active' : 'seg-item'"
                    class="px-3 py-1 text-xs cursor-pointer disabled:opacity-60"
                  >
                    系统代理
                  </button>
                  <button
                    @click="tunnelMode = 'tun'"
                    :disabled="connected"
                    :class="tunnelMode === 'tun' ? 'seg-item-active' : 'seg-item'"
                    class="px-3 py-1 text-xs cursor-pointer disabled:opacity-60"
                  >
                    TUN 网卡
                  </button>
                </div>
                <span class="text-xs font-mono-code text-[var(--color-muted-foreground)]">
                  {{ connected ? `127.0.0.1:${localPort} 运行中` : '未启动本地接管' }}
                </span>
              </div>

              <div class="flex items-center gap-2">
                <button v-if="connected" @click="copyShellProxy" class="btn-soft px-3 py-1.5 text-xs cursor-pointer">
                  {{ copiedShell ? '已复制终端代理' : '复制终端代理' }}
                </button>
                <button
                  @click="toggleConnect"
                  :disabled="busy"
                  :class="connected ? 'btn-danger-soft' : 'btn-navy'"
                  class="px-4 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
                >
                  {{ busy ? '处理中...' : connected ? '断开连接' : `连接已选 (${selectedNodeIds.length})` }}
                </button>
              </div>
            </div>
          </div>

          <!-- 环境接入工具栏与表格 -->
          <div class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h3 class="text-sm font-semibold text-[var(--color-foreground)]">环境接入</h3>
                <p class="text-xs text-[var(--color-muted-foreground)]">
                  {{ vpns.length }} 个环境，{{ selectedNodeIds.length }} 个已选接入
                </p>
              </div>

              <div class="flex items-center gap-2">
                <input
                  v-model="searchQuery"
                  type="search"
                  placeholder="搜索环境..."
                  class="mac-input px-3 py-1.5 text-xs w-44"
                />
                <select v-model="statusFilter" aria-label="筛选状态" class="mac-input px-2.5 py-1.5 text-xs cursor-pointer">
                  <option value="all">全部状态</option>
                  <option value="connected">在线</option>
                  <option value="stopped">已停止</option>
                </select>
                <button
                  @click="accessMethod === 'clash' ? openClashExport() : toggleConnect()"
                  :disabled="busy"
                  class="btn-navy px-4 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
                >
                  {{ accessMethod === 'clash' ? '一键导出所有环境' : connected ? '断开所有环境' : '一键接入所有环境' }}
                </button>
              </div>
            </div>

            <div class="mac-card overflow-hidden">
              <table class="w-full text-left border-collapse">
                <thead class="bg-[var(--color-card-subtle)] border-b border-[var(--color-border)] text-xs text-[var(--color-muted-foreground)]">
                  <tr>
                    <th class="px-5 py-3 font-medium">环境</th>
                    <th class="px-4 py-3 font-medium">访问规则</th>
                    <th class="px-4 py-3 font-medium">接入状态</th>
                    <th class="px-5 py-3 font-medium text-right">操作</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[var(--color-border)] text-xs">
                  <tr v-if="filteredVPNs.length === 0">
                    <td colspan="4" class="px-5 py-12 text-center text-[var(--color-muted-foreground)]">
                      暂无匹配的 VPN 环境
                    </td>
                  </tr>
                  <tr
                    v-for="node in filteredVPNs"
                    :key="node.id"
                    class="hover:bg-[var(--color-card-hover)] transition-colors"
                  >
                    <td class="px-5 py-3.5">
                      <div class="flex items-center gap-3">
                        <input
                          type="checkbox"
                          :checked="selectedNodeIds.includes(node.id)"
                          :disabled="connected || node.status !== 'connected'"
                          @change="toggleNodeSelection(node)"
                          class="w-4 h-4 accent-emerald-600 cursor-pointer"
                        />
                        <div class="w-8 h-8 rounded-lg bg-[var(--color-card-subtle)] border border-[var(--color-border)] flex items-center justify-center shrink-0">
                          <svg v-if="node.driver_type === 'openconnect'" class="w-4 h-4 text-sky-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                            <circle cx="12" cy="12" r="8" />
                            <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
                          </svg>
                          <svg v-else-if="node.driver_type === 'external_agent'" class="w-4 h-4 text-emerald-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
                          </svg>
                          <svg v-else class="w-4 h-4 text-indigo-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <rect x="4" y="5" width="16" height="14" rx="3" />
                          </svg>
                        </div>
                        <div class="min-w-0">
                          <div class="font-semibold text-sm text-[var(--color-foreground)]">{{ node.name }}</div>
                          <div class="text-[11px] text-[var(--color-muted-foreground)]">{{ driverLabel(node.driver_type) }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-3.5 font-mono-code text-[var(--color-foreground)]">
                      {{ parseRules(node.route_rules_json).length }} 条
                    </td>
                    <td class="px-4 py-3.5">
                      <div
                        :class="node.status === 'connected' ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-muted-foreground)]'"
                      >
                        {{ node.status === 'connected' ? '入口 TCP 可连接' : '节点已停止' }}
                      </div>
                      <div class="text-[11px] text-[var(--color-subtle-foreground)] mt-0.5">
                        {{ selectedNodeIds.includes(node.id) ? '已加入同步队列' : '未勾选' }}
                      </div>
                    </td>
                    <td class="px-5 py-3.5 text-right whitespace-nowrap">
                      <button
                        @click="detailNode = node"
                        class="text-xs font-medium text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer"
                      >
                        详情
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>
      </div>
    </main>

    <!-- 弹窗：环境详情 -->
    <div v-if="detailNode" class="fixed inset-0 bg-slate-950/50 flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-md mac-card p-6 space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">{{ detailNode.name }}</h2>
            <p class="text-xs text-[var(--color-muted-foreground)]">{{ driverLabel(detailNode.driver_type) }}</p>
          </div>
          <button @click="detailNode = null" class="btn-soft px-2.5 py-1 text-xs cursor-pointer">关闭</button>
        </div>

        <div class="space-y-2.5 text-xs">
          <div class="flex justify-between">
            <span class="text-[var(--color-muted-foreground)]">当前状态</span>
            <span :class="detailNode.status === 'connected' ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-muted-foreground)]'">
              {{ detailNode.status === 'connected' ? '在线可连接' : detailNode.status }}
            </span>
          </div>
          <div>
            <div class="text-[var(--color-muted-foreground)] mb-1.5">接管路由规则</div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="r in parseRules(detailNode.route_rules_json)"
                :key="r"
                class="px-2 py-1 rounded-md bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-xs"
              >
                {{ r }}
              </span>
              <span v-if="parseRules(detailNode.route_rules_json).length === 0" class="text-[var(--color-subtle-foreground)]">
                未配置规则
              </span>
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-3 border-t border-[var(--color-border)]">
          <button
            @click="() => { const id = detailNode!.id; detailNode = null; openClashExport(id) }"
            class="btn-navy px-4 py-1.5 text-xs font-medium cursor-pointer"
          >
            导出此环境 Clash 配置
          </button>
        </div>
      </div>
    </div>

    <!-- 弹窗：Clash 共存配置导出 -->
    <div v-if="showClashModal" class="fixed inset-0 bg-slate-950/50 flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-2xl mac-card p-6 space-y-4 max-h-[85vh] flex flex-col">
        <div class="flex items-center justify-between pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">Clash 共存配置导出</h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">
              粘贴至 Clash Verge 后即可与 Clash TUN 完美共存，无需开启本软件系统代理
            </p>
          </div>
          <button @click="showClashModal = false" class="btn-soft px-2.5 py-1 text-xs cursor-pointer">关闭</button>
        </div>

        <div class="seg-track flex items-center gap-1 text-xs">
          <button
            @click="clashTab = 'verge'"
            :class="clashTab === 'verge' ? 'seg-item-active' : 'seg-item'"
            class="flex-1 py-1.5 text-xs cursor-pointer"
          >
            Clash Verge 全局扩展脚本 (推荐)
          </button>
          <button
            @click="clashTab = 'yaml'"
            :class="clashTab === 'yaml' ? 'seg-item-active' : 'seg-item'"
            class="flex-1 py-1.5 text-xs cursor-pointer"
          >
            标准 YAML 片段
          </button>
        </div>

        <pre class="flex-1 min-h-0 p-4 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-xs text-[var(--color-foreground)] overflow-auto whitespace-pre-wrap select-text leading-relaxed">{{ clashTab === 'verge' ? clashVergeScript : clashYamlSnippet }}</pre>

        <div class="flex items-center justify-between gap-2 pt-2 border-t border-[var(--color-border)]">
          <span class="text-xs text-[var(--color-muted-foreground)]">
            {{ clashTab === 'verge' ? '步骤：打开 Clash Verge -> 订阅 -> 右键或底部「全局扩展脚本」粘贴保存' : '步骤：合并至 Clash 配置文件的 proxies 与 rules 顶部' }}
          </span>
          <button @click="copyClashContent" class="btn-navy px-4 py-2 text-xs font-medium shrink-0 cursor-pointer">
            {{ clashCopied ? '已复制' : '一键复制' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 弹窗：接入引导 -->
    <div v-if="showGuideModal" class="fixed inset-0 bg-slate-950/50 flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-md mac-card p-6 space-y-4">
        <div class="flex items-center justify-between pb-3 border-b border-[var(--color-border)]">
          <h2 class="text-base font-semibold text-[var(--color-foreground)]">网络接入引导</h2>
          <button @click="showGuideModal = false" class="btn-soft px-2.5 py-1 text-xs cursor-pointer">关闭</button>
        </div>
        <div class="space-y-3 text-xs text-[var(--color-muted-foreground)] leading-relaxed">
          <p><strong class="text-[var(--color-foreground)]">1. 平时开着 Clash（推荐）：</strong>选择「外部客户端 (Clash Verge Rev)」，点击「一键导出所有环境」，将脚本粘贴到 Clash Verge 的全局扩展脚本即可，浏览器、数据库、SSH 全部无缝直连。</p>
          <p><strong class="text-[var(--color-foreground)]">2. 未安装 Clash：</strong>切换为「内置内核接入 (sing-box)」，选择「系统代理」并点击「一键连接内核」，退出软件时会自动恢复系统网络。</p>
        </div>
      </div>
    </div>
  </div>
</template>
