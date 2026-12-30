<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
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

// 默认浅色精密工程风格，支持一键切换深色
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
const showLoginPassword = ref(false)

// 详情弹窗与 Clash 弹窗
const detailNode = ref<VPNNode | null>(null)
const showClashModal = ref(false)
const clashTab = ref<'verge' | 'yaml'>('verge')
const clashVergeScript = ref('')
const clashYamlSnippet = ref('')
const clashFullYaml = ref('')
const clashSubscribeUrl = ref('')
const clashCopied = ref(false)
const clashSubCopied = ref(false)
const clashWriting = ref(false)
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

function selectAllOnline() {
  if (connected.value) return
  selectedNodeIds.value = vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)
}

function clearSelection() {
  if (connected.value) return
  selectedNodeIds.value = []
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
      full_yaml?: string
      subscribe_url?: string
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
    clashFullYaml.value = res.full_yaml || res.yaml_snippet
    clashSubscribeUrl.value = res.subscribe_url || buildSubscribeUrl(targetIds)
    showClashModal.value = true
  } catch (err: any) {
    errorMsg.value = err.message || '获取 Clash 配置失败（请确认服务端已更新）'
  } finally {
    busy.value = false
  }
}

function buildSubscribeUrl(nodeIds?: number[]): string {
  if (!session.value) return ''
  const base = session.value.serverUrl.replace(/\/+$/, '')
  const params = new URLSearchParams({ token: session.value.sessionToken })
  if (nodeIds && nodeIds.length > 0) {
    params.set('nodes', nodeIds.join(','))
  }
  return `${base}/api/v1/sub/clash?${params.toString()}`
}

function importToClash(singleNodeId?: number) {
  if (!session.value) return
  errorMsg.value = ''
  const targetIds = singleNodeId
    ? [singleNodeId]
    : selectedNodeIds.value.length > 0
      ? selectedNodeIds.value
      : vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)

  if (targetIds.length === 0) {
    errorMsg.value = '暂无在线的 VPN 环境可供导入 Clash'
    return
  }

  const subUrl = clashSubscribeUrl.value && !singleNodeId ? clashSubscribeUrl.value : buildSubscribeUrl(targetIds)
  clashSubscribeUrl.value = subUrl
  const schemeUrl = `clash://install-config?url=${encodeURIComponent(subUrl)}&name=${encodeURIComponent('MeshGate')}`
  const a = document.createElement('a')
  a.href = schemeUrl
  a.style.display = 'none'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  notify('已尝试唤起本机 Clash 导入 MeshGate 订阅，请在客户端确认添加')
}

function copySubscribeUrl() {
  const url = clashSubscribeUrl.value || buildSubscribeUrl()
  if (!url) return
  navigator.clipboard?.writeText(url)
  clashSubCopied.value = true
  notify('已复制 Clash 订阅链接，可直接粘贴到 Clash 新增订阅')
  setTimeout(() => (clashSubCopied.value = false), 2000)
}

async function writeClashVergeScript() {
  if (!isTauri.value || !clashVergeScript.value) return
  errorMsg.value = ''
  clashWriting.value = true
  try {
    const path = await invoke<string>('install_clash_verge_script', {
      script: clashVergeScript.value,
    })
    notify(`已写入 ${path}，请在 Clash Verge 重载配置生效`)
  } catch (err: any) {
    errorMsg.value = String(err || '写入 Clash Verge 脚本失败')
  } finally {
    clashWriting.value = false
  }
}

function downloadClashFile() {
  const isVerge = clashTab.value === 'verge'
  const content = isVerge ? clashVergeScript.value : (clashFullYaml.value || clashYamlSnippet.value)
  const filename = isVerge ? 'MeshGate-verge-script.js' : 'MeshGate.yaml'
  const mime = isVerge ? 'text/javascript;charset=utf-8' : 'text/yaml;charset=utf-8'
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  notify(`已下载 ${filename}`)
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

function driverTone(driver: string): string {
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

function handleGlobalKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  if (showClashModal.value) {
    showClashModal.value = false
  } else if (showGuideModal.value) {
    showGuideModal.value = false
  } else if (detailNode.value) {
    detailNode.value = null
  }
}

onMounted(async () => {
  applyTheme(theme.value)
  window.addEventListener('keydown', handleGlobalKeydown)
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

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <!-- 登录页：统一精密工程点阵风 -->
  <div v-if="!session" class="min-h-screen ops-grid-bg flex items-center justify-center p-6 relative">
    <button
      @click="toggleTheme"
      :aria-label="theme === 'light' ? '切换为深色模式' : '切换为浅色模式'"
      class="btn-soft fixed top-5 right-5 px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
    >
      <svg v-if="theme === 'dark'" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <circle cx="12" cy="12" r="4" />
        <path stroke-linecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
      </svg>
      <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
      </svg>
      <span>{{ theme === 'light' ? '深色模式' : '浅色模式' }}</span>
    </button>

    <div class="w-full max-w-[400px] mac-card p-8 space-y-6">
      <div class="flex items-center gap-3 pb-5 border-b border-[var(--color-border)]">
        <div class="w-10 h-10 rounded-xl overflow-hidden shrink-0 shadow-sm ring-1 ring-slate-900/10">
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
          <h1 class="font-mono-code font-semibold text-base tracking-tight text-[var(--color-foreground)]">MeshGate</h1>
          <p class="text-xs text-[var(--color-muted-foreground)]">多项目并发分流 · 轻量化桌面客户端</p>
        </div>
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
        <div class="space-y-1.5">
          <label for="gw-url" class="block text-xs font-medium text-[var(--color-muted-foreground)]">网关服务器地址</label>
          <input
            id="gw-url"
            v-model="loginForm.serverUrl"
            required
            placeholder="http://10.233.106.183:8080"
            class="mac-input w-full px-3 py-2 text-xs font-mono-code"
          />
          <div v-if="savedGateways.length > 0" class="flex flex-wrap gap-1.5 pt-1">
            <button
              v-for="gw in savedGateways"
              :key="gw.url"
              type="button"
              @click="loginForm.serverUrl = gw.url"
              class="px-2 py-0.5 rounded-md bg-[var(--color-card-subtle)] border border-[var(--color-border)] hover:border-[var(--color-primary-border)] text-[11px] font-mono-code text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer transition-colors"
            >
              {{ gw.url.replace(/^https?:\/\//, '') }}
            </button>
          </div>
        </div>

        <div>
          <label for="user-name" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">账号</label>
          <input
            id="user-name"
            v-model="loginForm.username"
            required
            autocomplete="username"
            placeholder="请输入公司分配的账号"
            class="mac-input w-full px-3 py-2 text-xs"
          />
        </div>

        <div>
          <label for="user-pass" class="block text-xs font-medium text-[var(--color-muted-foreground)] mb-1.5">密码</label>
          <div class="relative">
            <input
              id="user-pass"
              v-model="loginForm.password"
              :type="showLoginPassword ? 'text' : 'password'"
              required
              autocomplete="current-password"
              placeholder="请输入密码"
              class="mac-input w-full pl-3 pr-9 py-2 text-xs"
            />
            <button
              type="button"
              @click="showLoginPassword = !showLoginPassword"
              :aria-label="showLoginPassword ? '隐藏密码' : '显示密码'"
              class="absolute right-2 top-1/2 -translate-y-1/2 p-1 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer"
            >
              <svg v-if="showLoginPassword" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M3 3l18 18" />
              </svg>
              <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
              </svg>
            </button>
          </div>
        </div>

        <button
          type="submit"
          :disabled="busy"
          class="btn-navy w-full py-2.5 text-xs font-semibold cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '正在连接网关...' : '登录并同步环境' }}
        </button>
      </form>
    </div>
  </div>

  <!-- 主工作台：双栏布局 -->
  <div v-else class="min-h-screen flex bg-[var(--color-background)]">
    <!-- 左侧栏 (256px) -->
    <aside class="w-[256px] shrink-0 mac-sidebar p-4 flex flex-col justify-between gap-4 sticky top-0 h-screen">
      <div class="space-y-4">
        <!-- 品牌标识 -->
        <div class="flex items-center gap-2.5 px-1.5 pt-1">
          <div class="w-8 h-8 rounded-lg overflow-hidden shrink-0 ring-1 ring-slate-900/10">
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
            <div class="text-[10px] text-[var(--color-muted-foreground)] truncate">MeshGate Desktop</div>
          </div>
        </div>

        <!-- 公司 VPN 连接主卡 -->
        <div class="mac-card p-3.5 space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span
                :class="
                  connected
                    ? 'status-dot-live'
                    : accessMethod === 'clash'
                      ? 'bg-[var(--color-primary)]'
                      : 'bg-[var(--color-subtle-foreground)]'
                "
                class="w-2.5 h-2.5 rounded-full shrink-0"
              ></span>
              <span class="font-semibold text-xs text-[var(--color-foreground)]">公司 VPN 状态</span>
            </div>
            <span
              :class="
                connected
                  ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                  : accessMethod === 'clash'
                    ? 'bg-[var(--color-primary-subtle)] text-[var(--color-primary-text)] border-[var(--color-primary-border)]'
                    : 'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border)]'
              "
              class="px-2 py-0.5 rounded-full border text-[10px] font-medium whitespace-nowrap"
            >
              {{ connected ? '已连接' : accessMethod === 'clash' ? 'Clash 模式' : '待连接' }}
            </span>
          </div>

          <div class="space-y-1 text-xs">
            <div class="font-mono-code text-[11px] text-[var(--color-foreground)] truncate">
              {{ connected ? `sing-box · ${tunnelMode === 'tun' ? 'TUN 网卡' : `127.0.0.1:${localPort}`}` : `用户 · ${session.displayName}` }}
            </div>
            <div class="text-[11px] text-[var(--color-muted-foreground)]">
              已选 {{ selectedNodeIds.length }} / 在线 {{ onlineCount }} 个项目环境
            </div>
          </div>

          <button
            @click="toggleConnect"
            :disabled="busy"
            :class="connected ? 'btn-danger-soft' : 'btn-navy'"
            class="w-full py-2 text-xs font-semibold cursor-pointer disabled:opacity-50"
          >
            {{ busy ? '处理中...' : connected ? '断开内核连接' : '一键连接内核' }}
          </button>
        </div>

        <!-- 已保存网关列表 -->
        <div class="space-y-2 pt-1">
          <div class="flex items-center justify-between px-1.5 text-[11px] text-[var(--color-muted-foreground)]">
            <span>已保存网关 ({{ savedGateways.length || 1 }})</span>
            <div class="flex items-center gap-2">
              <button @click="loadMyVPNs(true)" class="hover:text-[var(--color-foreground)] cursor-pointer">刷新</button>
              <button @click="handleLogout" class="hover:text-[var(--color-foreground)] cursor-pointer">切换</button>
            </div>
          </div>

          <div class="space-y-1.5">
            <div
              v-for="gw in savedGateways"
              :key="gw.url"
              @click="switchGateway(gw.url)"
              :class="
                gw.url === session.serverUrl
                  ? 'bg-[var(--color-card)] border-[var(--color-primary-border)] shadow-sm'
                  : 'border-transparent hover:bg-[var(--color-card-hover)]'
              "
              class="p-2.5 rounded-xl border flex items-center gap-2.5 cursor-pointer transition-colors relative overflow-hidden"
            >
              <span
                v-if="gw.url === session.serverUrl"
                :class="connected ? 'bg-[var(--color-accent)]' : 'bg-[var(--color-primary)]'"
                class="w-1 h-7 rounded-full shrink-0"
              ></span>
              <div class="min-w-0 flex-1">
                <div class="text-xs font-semibold text-[var(--color-foreground)] truncate">{{ gw.name }}</div>
                <div class="text-[11px] font-mono-code text-[var(--color-muted-foreground)] truncate">
                  {{ gw.url.replace(/^https?:\/\//, '') }}
                </div>
                <div class="text-[10px] text-[var(--color-subtle-foreground)]">
                  同步于 {{ gw.lastSync }}
                </div>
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
          class="w-full px-3 py-2 text-xs flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <circle cx="6" cy="12" r="2.5" />
              <circle cx="18" cy="6" r="2.5" />
              <circle cx="18" cy="18" r="2.5" />
              <path stroke-linecap="round" d="M8.3 10.8L15.7 7.2M8.3 13.2L15.7 16.8" />
            </svg>
            <span>环境总览</span>
          </span>
          <span class="font-mono-code text-[11px] opacity-75">{{ vpns.length }}</span>
        </button>

        <button
          @click="activeView = 'access'"
          :class="activeView === 'access' ? 'nav-pill-active' : 'nav-pill'"
          class="w-full px-3 py-2 text-xs flex items-center justify-between cursor-pointer"
        >
          <span class="flex items-center gap-2.5">
            <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 007.54.54l2-2a5 5 0 00-7.07-7.07l-1.72 1.71" />
              <path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 00-7.54-.54l-2 2a5 5 0 007.07 7.07l1.71-1.71" />
            </svg>
            <span>网络接入</span>
          </span>
          <span class="font-mono-code text-[11px] opacity-75">{{ selectedNodeIds.length }}</span>
        </button>
      </nav>
    </aside>

    <!-- 右侧主工作区 -->
    <main class="flex-1 min-w-0 flex flex-col">
      <!-- 顶部网关头部 + 动态三段式链路拓扑条 -->
      <header class="bg-[var(--color-card)] border-b border-[var(--color-border)] px-6 py-4 space-y-4">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <div class="flex items-center gap-2.5">
              <h1 class="text-base font-semibold text-[var(--color-foreground)]">公司 VPN 网关</h1>
              <span class="text-[11px] text-[var(--color-muted-foreground)] font-mono-code truncate">
                {{ session.serverUrl }}
              </span>
            </div>
            <div class="text-[11px] text-[var(--color-subtle-foreground)] mt-0.5">
              上次同步 {{ session.syncedAt }} · 支持多项目 CIDR 与域名后缀并发分流
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button @click="loadMyVPNs(true)" class="btn-soft px-3 py-1.5 text-xs font-medium flex items-center gap-1.5 cursor-pointer">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5M5.6 15A7.5 7.5 0 0019 12M18.4 9A7.5 7.5 0 005 12" />
              </svg>
              <span>刷新</span>
            </button>
            <button @click="toggleTheme" :aria-label="theme === 'light' ? '切换深色模式' : '切换浅色模式'" class="btn-soft p-1.5 cursor-pointer">
              <svg v-if="theme === 'dark'" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <circle cx="12" cy="12" r="4" />
                <path stroke-linecap="round" d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32l1.41-1.41" />
              </svg>
              <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
              </svg>
            </button>
            <button @click="handleLogout" class="btn-danger-soft px-3 py-1.5 text-xs cursor-pointer">
              退出
            </button>
          </div>
        </div>

        <!-- 动态三段式链路状态拓扑条 -->
        <div class="grid grid-cols-[auto_1fr_auto_1fr_auto] items-center gap-3">
          <div class="px-3 py-2 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] flex items-center gap-2.5">
            <div class="w-6 h-6 rounded-md bg-[var(--color-primary-subtle)] text-[var(--color-primary-text)] flex items-center justify-center shrink-0">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <rect x="3" y="4" width="18" height="12" rx="2" />
                <path stroke-linecap="round" d="M8 20h8M12 16v4" />
              </svg>
            </div>
            <div>
              <div class="text-[11px] font-semibold text-[var(--color-foreground)]">本机终端</div>
              <div class="text-[10px] font-mono-code text-[var(--color-muted-foreground)]">
                {{ connected ? `127.0.0.1:${localPort}` : accessMethod === 'clash' ? 'Clash TUN' : '待接管' }}
              </div>
            </div>
          </div>

          <div :class="connected ? 'topo-track-active' : accessMethod === 'clash' ? 'topo-track-clash' : 'topo-track'"></div>

          <div class="px-3 py-2 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] flex items-center gap-2.5">
            <div
              :class="connected ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)]' : 'bg-[var(--color-primary-subtle)] text-[var(--color-primary-text)]'"
              class="w-6 h-6 rounded-md flex items-center justify-center shrink-0"
            >
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 4v5c0 5-3.5 8.5-7 9-3.5-.5-7-4-7-9V7l7-4z" />
              </svg>
            </div>
            <div>
              <div class="text-[11px] font-semibold text-[var(--color-foreground)]">统一鉴权网关</div>
              <div class="text-[10px] font-mono-code text-[var(--color-muted-foreground)]">{{ serverHost }}:10800</div>
            </div>
          </div>

          <div :class="connected ? 'topo-track-active' : onlineCount > 0 ? 'topo-track-clash' : 'topo-track'"></div>

          <div class="px-3 py-2 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] flex items-center gap-2.5">
            <div class="w-6 h-6 rounded-md bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] flex items-center justify-center shrink-0">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M5 12h14M12 5l7 7-7 7" />
              </svg>
            </div>
            <div>
              <div class="text-[11px] font-semibold text-[var(--color-foreground)]">项目 VPN 节点</div>
              <div class="text-[10px] font-medium text-[var(--color-accent-text)] font-mono-code">{{ onlineCount }} / {{ vpns.length }} 在线</div>
            </div>
          </div>
        </div>
      </header>

      <!-- 主内容容器 -->
      <div class="flex-1 p-6 space-y-5 overflow-y-auto">
        <div
          v-if="toastMsg"
          role="status"
          class="px-4 py-2.5 rounded-xl bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] text-[var(--color-accent-text)] text-xs font-medium flex items-center gap-2"
        >
          <svg class="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
          </svg>
          <span>{{ toastMsg }}</span>
        </div>
        <div
          v-if="errorMsg"
          role="alert"
          class="px-4 py-2.5 rounded-xl bg-[var(--color-destructive-subtle)] border border-[var(--color-destructive-border)] text-[var(--color-destructive-text)] text-xs flex justify-between items-center gap-2"
        >
          <span>{{ errorMsg }}</span>
          <button @click="errorMsg = ''" class="underline shrink-0 cursor-pointer">关闭</button>
        </div>

        <!-- 视图一：环境总览（点阵画布） -->
        <section v-if="activeView === 'overview'" class="dot-canvas p-5 min-h-[440px] flex flex-col gap-4">
          <div class="flex items-center justify-between gap-3">
            <div>
              <h2 class="text-sm font-semibold text-[var(--color-foreground)]">已授权项目环境</h2>
              <p class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5">点击任意卡片查看路由规则与导出 Clash 配置</p>
            </div>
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
            :class="overviewLayout === 'grid' ? 'grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5' : 'space-y-2.5'"
          >
            <div
              v-for="node in vpns"
              :key="node.id"
              @click="detailNode = node"
              class="mac-subcard p-4 space-y-3 cursor-pointer"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="flex items-center gap-3 min-w-0">
                  <div :class="driverTone(node.driver_type)" class="w-9 h-9 rounded-xl border flex items-center justify-center shrink-0">
                    <svg v-if="node.driver_type === 'openconnect'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                      <circle cx="12" cy="12" r="8" />
                      <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
                    </svg>
                    <svg v-else-if="node.driver_type === 'external_agent'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
                      <path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4" />
                    </svg>
                    <svg v-else-if="node.driver_type === 'easyconnect'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M6 8h10l-4 4h6l-6 5" />
                    </svg>
                    <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                      <rect x="4" y="5" width="16" height="14" rx="3" />
                      <path stroke-linecap="round" d="M8 12h8" />
                    </svg>
                  </div>
                  <div class="min-w-0">
                    <div class="font-semibold text-sm text-[var(--color-foreground)] truncate">{{ node.name }}</div>
                    <div class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5 truncate">
                      {{ driverLabel(node.driver_type) }}
                    </div>
                  </div>
                </div>

                <span
                  :class="
                    node.status === 'connected'
                      ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                      : 'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]'
                  "
                  class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full border text-[10px] font-medium shrink-0 whitespace-nowrap"
                >
                  <span :class="node.status === 'connected' ? 'status-dot-live' : 'bg-[var(--color-subtle-foreground)]'" class="w-1.5 h-1.5 rounded-full"></span>
                  <span>{{ node.status === 'connected' ? '运行中' : '已停止' }}</span>
                </span>
              </div>

              <div class="flex items-center justify-between gap-2 pt-2 border-t border-[var(--color-border)]">
                <div class="flex items-center gap-1.5 min-w-0 overflow-hidden">
                  <span
                    v-for="r in parseRules(node.route_rules_json).slice(0, 2)"
                    :key="r"
                    class="px-1.5 py-0.5 rounded bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-[10px] text-[var(--color-muted-foreground)] truncate max-w-[120px]"
                  >
                    {{ r }}
                  </span>
                  <span v-if="parseRules(node.route_rules_json).length === 0" class="text-[10px] text-[var(--color-subtle-foreground)]">
                    未配置规则
                  </span>
                </div>
                <span class="text-[10px] font-mono-code text-[var(--color-muted-foreground)] shrink-0 whitespace-nowrap">
                  {{ parseRules(node.route_rules_json).length }} 条规则
                </span>
              </div>
            </div>
          </div>
        </section>

        <!-- 视图二：网络接入 -->
        <section v-if="activeView === 'access'" class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <h2 class="text-sm font-semibold text-[var(--color-foreground)]">网络接入方式</h2>
              <p class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5">按需选择外部 Clash 共存模式或内置 sing-box 内核</p>
            </div>
            <button
              @click="showGuideModal = true"
              class="btn-soft px-3 py-1.5 text-xs font-medium cursor-pointer"
            >
              接入引导
            </button>
          </div>

          <!-- 接入方式切换卡 -->
          <div class="mac-card divide-y divide-[var(--color-border)]">
            <div class="px-5 py-3.5 flex flex-wrap items-center gap-4">
              <span class="text-xs font-medium text-[var(--color-muted-foreground)] shrink-0">接入模式</span>
              <div class="seg-track flex items-center gap-1 text-xs">
                <button
                  @click="accessMethod = 'clash'"
                  :class="accessMethod === 'clash' ? 'seg-item-active' : 'seg-item'"
                  class="px-3.5 py-1.5 text-xs whitespace-nowrap cursor-pointer"
                >
                  外部客户端 (Clash Verge Rev)
                </button>
                <button
                  @click="accessMethod = 'builtin'"
                  :class="accessMethod === 'builtin' ? 'seg-item-active' : 'seg-item'"
                  class="px-3.5 py-1.5 text-xs whitespace-nowrap cursor-pointer"
                >
                  内置内核 (sing-box)
                </button>
              </div>
            </div>

            <!-- 外部 Clash 客户端条 -->
            <div v-if="accessMethod === 'clash'" class="px-5 py-4 flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="w-9 h-9 rounded-xl bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] flex items-center justify-center shrink-0">
                  <svg class="w-4 h-4 text-[var(--color-primary-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M10 13a5 5 0 007.54.54l2-2a5 5 0 00-7.07-7.07l-1.72 1.71" />
                    <path stroke-linecap="round" stroke-linejoin="round" d="M14 11a5 5 0 00-7.54-.54l-2 2a5 5 0 007.07 7.07l1.71-1.71" />
                  </svg>
                </div>
                <div>
                  <div class="flex items-center gap-2 flex-wrap">
                    <span class="font-semibold text-xs text-[var(--color-foreground)]">Clash Verge Rev / ClashX 共存</span>
                    <span class="px-2 py-0.5 rounded-full bg-[var(--color-accent-subtle)] border border-[var(--color-accent-border)] text-[var(--color-accent-text)] text-[10px] font-medium whitespace-nowrap">
                      推荐 · 不影响原有机场
                    </span>
                  </div>
                  <div class="text-[11px] text-[var(--color-muted-foreground)] mt-0.5">
                    生成全局扩展脚本并粘贴至 Clash，无需开启本软件系统代理，避免冲突
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-2">
                <button @click="openClashExport()" :disabled="busy" class="btn-soft px-3 py-1.5 text-xs cursor-pointer disabled:opacity-50">
                  配置与脚本
                </button>
                <button @click="importToClash()" :disabled="busy" class="btn-navy px-3.5 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50">
                  一键导入 Clash
                </button>
              </div>
            </div>

            <!-- 内置 sing-box 内核条 -->
            <div v-else class="px-5 py-4 flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-4 flex-wrap">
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
                  :class="connected ? 'btn-danger-soft' : 'btn-accent'"
                  class="px-4 py-1.5 text-xs font-semibold cursor-pointer disabled:opacity-50"
                >
                  {{ busy ? '处理中...' : connected ? '断开连接' : `连接已选 (${selectedNodeIds.length})` }}
                </button>
              </div>
            </div>
          </div>

          <!-- 环境接入工具栏与表格 -->
          <div class="space-y-3 pt-1">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <div>
                  <h3 class="text-xs font-semibold text-[var(--color-foreground)]">可接入环境列表</h3>
                  <p class="text-[11px] text-[var(--color-muted-foreground)]">
                    {{ vpns.length }} 个环境，已选 {{ selectedNodeIds.length }} 个
                  </p>
                </div>
                <div class="flex items-center gap-1.5 text-[11px]">
                  <button @click="selectAllOnline" :disabled="connected" class="btn-soft px-2 py-1 text-[11px] cursor-pointer disabled:opacity-50">
                    全选在线
                  </button>
                  <button @click="clearSelection" :disabled="connected" class="btn-soft px-2 py-1 text-[11px] cursor-pointer disabled:opacity-50">
                    清空
                  </button>
                </div>
              </div>

              <div class="flex items-center gap-2 flex-wrap">
                <input
                  v-model="searchQuery"
                  type="search"
                  placeholder="搜索环境名称或协议..."
                  class="mac-input px-3 py-1.5 text-xs w-44"
                />
                <select v-model="statusFilter" aria-label="筛选状态" class="mac-input px-2.5 py-1.5 text-xs cursor-pointer">
                  <option value="all">全部状态</option>
                  <option value="connected">在线</option>
                  <option value="stopped">已停止</option>
                </select>
                <button
                  @click="accessMethod === 'clash' ? importToClash() : toggleConnect()"
                  :disabled="busy"
                  class="btn-navy px-3.5 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50 whitespace-nowrap"
                >
                  {{ accessMethod === 'clash' ? '一键导入 Clash' : connected ? '断开所有环境' : '一键接入所有在线' }}
                </button>
              </div>
            </div>

            <div class="mac-card overflow-x-auto">
              <table class="w-full text-left border-collapse">
                <thead class="bg-[var(--color-card-subtle)] border-b border-[var(--color-border)] text-[11px] text-[var(--color-muted-foreground)]">
                  <tr>
                    <th class="px-5 py-2.5 font-medium">环境</th>
                    <th class="px-4 py-2.5 font-medium">访问规则</th>
                    <th class="px-4 py-2.5 font-medium">接入状态</th>
                    <th class="px-5 py-2.5 font-medium text-right">操作</th>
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
                    <td class="px-5 py-3">
                      <div class="flex items-center gap-3">
                        <input
                          type="checkbox"
                          :checked="selectedNodeIds.includes(node.id)"
                          :disabled="connected || node.status !== 'connected'"
                          @change="toggleNodeSelection(node)"
                          class="w-4 h-4 accent-emerald-600 cursor-pointer shrink-0"
                        />
                        <div :class="driverTone(node.driver_type)" class="w-8 h-8 rounded-lg border flex items-center justify-center shrink-0">
                          <svg v-if="node.driver_type === 'openconnect'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                            <circle cx="12" cy="12" r="8" />
                            <path d="M7.5 6.5c2 3.5 2 7.5 0 11M16.5 6.5c-2 3.5-2 7.5 0 11" />
                          </svg>
                          <svg v-else-if="node.driver_type === 'external_agent'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7 3.5v5.5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6.5L12 3z" />
                          </svg>
                          <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" aria-hidden="true">
                            <rect x="4" y="5" width="16" height="14" rx="3" />
                          </svg>
                        </div>
                        <div class="min-w-0">
                          <div class="font-semibold text-xs text-[var(--color-foreground)] truncate">{{ node.name }}</div>
                          <div class="text-[11px] text-[var(--color-muted-foreground)]">{{ driverLabel(node.driver_type) }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-3 font-mono-code text-[var(--color-foreground)] whitespace-nowrap">
                      {{ parseRules(node.route_rules_json).length }} 条
                    </td>
                    <td class="px-4 py-3 whitespace-nowrap">
                      <span
                        :class="
                          node.status === 'connected'
                            ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                            : 'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]'
                        "
                        class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full border text-[10px] font-medium whitespace-nowrap"
                      >
                        <span :class="node.status === 'connected' ? 'status-dot-live' : 'bg-[var(--color-subtle-foreground)]'" class="w-1.5 h-1.5 rounded-full"></span>
                        <span>{{ node.status === 'connected' ? '入口可连接' : '节点已停止' }}</span>
                      </span>
                    </td>
                    <td class="px-5 py-3 text-right whitespace-nowrap space-x-2">
                      <button
                        v-if="node.status === 'connected'"
                        @click="openClashExport(node.id)"
                        class="text-[11px] font-medium text-[var(--color-primary-text)] hover:underline cursor-pointer"
                      >
                        导出
                      </button>
                      <button
                        @click="detailNode = node"
                        class="text-[11px] font-medium text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] cursor-pointer"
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
    <div v-if="detailNode" @click.self="detailNode = null" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-md mac-dialog p-6 space-y-4">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">{{ detailNode.name }}</h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">{{ driverLabel(detailNode.driver_type) }}</p>
          </div>
          <button @click="detailNode = null" aria-label="关闭弹窗" class="btn-soft p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="space-y-3 text-xs">
          <div class="flex justify-between items-center">
            <span class="text-[var(--color-muted-foreground)]">当前状态</span>
            <span
              :class="
                detailNode.status === 'connected'
                  ? 'bg-[var(--color-accent-subtle)] text-[var(--color-accent-text)] border-[var(--color-accent-border)]'
                  : 'bg-[var(--color-card-subtle)] text-[var(--color-muted-foreground)] border-[var(--color-border-strong)]'
              "
              class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-[11px] font-medium whitespace-nowrap"
            >
              <span :class="detailNode.status === 'connected' ? 'status-dot-live' : 'bg-[var(--color-subtle-foreground)]'" class="w-1.5 h-1.5 rounded-full"></span>
              <span>{{ detailNode.status === 'connected' ? '在线可连接' : detailNode.status }}</span>
            </span>
          </div>
          <div>
            <div class="text-[var(--color-muted-foreground)] mb-1.5">接管路由规则</div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="r in parseRules(detailNode.route_rules_json)"
                :key="r"
                class="px-2 py-1 rounded-md bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-xs whitespace-nowrap"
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
          <button @click="detailNode = null" class="btn-soft px-3 py-1.5 text-xs cursor-pointer">关闭</button>
          <button
            @click="() => { const id = detailNode!.id; detailNode = null; openClashExport(id) }"
            class="btn-navy px-4 py-1.5 text-xs font-medium cursor-pointer"
          >
            导出 Clash 配置
          </button>
        </div>
      </div>
    </div>

    <!-- 弹窗：Clash 共存配置导出 -->
    <div v-if="showClashModal" @click.self="showClashModal = false" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-2xl mac-dialog p-6 space-y-4 max-h-[85vh] flex flex-col">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <div>
            <h2 class="text-base font-semibold text-[var(--color-foreground)]">Clash 共存配置导出</h2>
            <p class="text-xs text-[var(--color-muted-foreground)] mt-0.5">
              粘贴至 Clash Verge 后即可与 Clash TUN 完美共存，无需开启本软件系统代理
            </p>
          </div>
          <button @click="showClashModal = false" aria-label="关闭弹窗" class="btn-soft p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="p-3 rounded-xl bg-[var(--color-primary-subtle)] border border-[var(--color-primary-border)] flex flex-wrap items-center justify-between gap-2.5">
          <div class="min-w-0 flex-1">
            <div class="text-[11px] font-semibold text-[var(--color-primary-text)]">一键导入订阅（推荐）</div>
            <div class="text-[11px] font-mono-code text-[var(--color-muted-foreground)] truncate mt-0.5">
              {{ clashSubscribeUrl || buildSubscribeUrl() }}
            </div>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <button @click="copySubscribeUrl" class="btn-soft px-2.5 py-1.5 text-xs cursor-pointer">
              {{ clashSubCopied ? '已复制链接' : '复制订阅链接' }}
            </button>
            <button @click="importToClash()" class="btn-navy px-3 py-1.5 text-xs font-medium cursor-pointer">
              唤起 Clash 导入
            </button>
          </div>
        </div>

        <div class="seg-track flex items-center gap-1 text-xs">
          <button
            @click="clashTab = 'verge'"
            :class="clashTab === 'verge' ? 'seg-item-active' : 'seg-item'"
            class="flex-1 py-1.5 text-xs cursor-pointer"
          >
            Clash Verge 全局扩展脚本 (推荐共存)
          </button>
          <button
            @click="clashTab = 'yaml'"
            :class="clashTab === 'yaml' ? 'seg-item-active' : 'seg-item'"
            class="flex-1 py-1.5 text-xs cursor-pointer"
          >
            完整 YAML 订阅 / 片段
          </button>
        </div>

        <pre class="flex-1 min-h-0 p-4 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)] font-mono-code text-xs text-[var(--color-foreground)] overflow-auto whitespace-pre-wrap select-text leading-relaxed">{{ clashTab === 'verge' ? clashVergeScript : (clashFullYaml || clashYamlSnippet) }}</pre>

        <div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-[var(--color-border)]">
          <span class="text-[11px] text-[var(--color-muted-foreground)]">
            {{ clashTab === 'verge' ? '步骤：点击「一键写入」或复制粘贴到 Clash Verge → 订阅 → 全局扩展脚本' : '步骤：直接唤起 Clash 导入订阅，或下载 YAML 文件拖入客户端' }}
          </span>
          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="isTauri && clashTab === 'verge'"
              @click="writeClashVergeScript"
              :disabled="clashWriting"
              class="btn-accent px-3 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
            >
              {{ clashWriting ? '写入中...' : '一键写入 Clash Verge' }}
            </button>
            <button @click="downloadClashFile" class="btn-soft px-3 py-1.5 text-xs cursor-pointer">
              下载文件
            </button>
            <button @click="copyClashContent" class="btn-navy px-3.5 py-1.5 text-xs font-medium cursor-pointer">
              {{ clashCopied ? '已复制' : '一键复制' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 弹窗：接入引导 -->
    <div v-if="showGuideModal" @click.self="showGuideModal = false" class="fixed inset-0 bg-[var(--color-overlay)] backdrop-blur-sm flex items-center justify-center p-4 z-50">
      <div role="dialog" aria-modal="true" class="w-full max-w-md mac-dialog p-6 space-y-4">
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-[var(--color-border)]">
          <h2 class="text-base font-semibold text-[var(--color-foreground)]">网络接入引导</h2>
          <button @click="showGuideModal = false" aria-label="关闭弹窗" class="btn-soft p-1.5 cursor-pointer">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
        <div class="space-y-3 text-xs text-[var(--color-muted-foreground)] leading-relaxed">
          <div class="p-3 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)]">
            <strong class="block text-[var(--color-foreground)] mb-1">1. 平时开着 Clash（推荐）</strong>
            选择「外部客户端 (Clash Verge Rev)」，点击「导出 Clash 脚本」，将脚本粘贴到 Clash Verge 的全局扩展脚本即可，浏览器、数据库、SSH 全部无缝直连。
          </div>
          <div class="p-3 rounded-xl bg-[var(--color-card-subtle)] border border-[var(--color-border)]">
            <strong class="block text-[var(--color-foreground)] mb-1">2. 未安装 Clash</strong>
            切换为「内置内核 (sing-box)」，选择「系统代理」并点击「一键连接内核」，退出软件时会自动恢复系统网络。
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
