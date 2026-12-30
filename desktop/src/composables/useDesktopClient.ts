import { computed, ref } from 'vue'
import { invoke } from '@tauri-apps/api/core'
import type { AccessMethod, SavedGateway, SessionState, TunnelMode, VPNNode } from '../types'
import { formatNowShort } from '../utils/format'

interface ClientCallbacks {
  notify: (msg: string) => void
  setError: (msg: string) => void
  clearError: () => void
}

export function useDesktopClient(cb: ClientCallbacks) {
  const isTauri = computed(() => typeof window !== 'undefined' && '__TAURI_INTERNALS__' in window)

  const session = ref<SessionState | null>(null)
  const savedGateways = ref<SavedGateway[]>([])
  const vpns = ref<VPNNode[]>([])
  const selectedNodeIds = ref<number[]>([])
  const accessMethod = ref<AccessMethod>('clash')
  const tunnelMode = ref<TunnelMode>('proxy')
  const localPort = ref(17890)
  const connected = ref(false)
  const busy = ref(false)

  const clashVergeScript = ref('')
  const clashYamlSnippet = ref('')
  const clashFullYaml = ref('')
  const clashSubscribeUrl = ref('')
  const clashWriting = ref(false)
  const showClashModal = ref(false)

  const defaultServerUrl = ref(localStorage.getItem('vpn_desktop_server') || 'http://127.0.0.1:8080')
  const onlineCount = computed(() => vpns.value.filter((v) => v.status === 'connected').length)
  const serverHost = computed(() => {
    if (!session.value) return ''
    return session.value.serverUrl.replace(/^https?:\/\//, '').replace(/:\d+.*$/, '')
  })

  function saveGatewayHistory(url: string) {
    const clean = url.replace(/\/+$/, '')
    const now = formatNowShort()
    const list = savedGateways.value.filter((g) => g.url !== clean)
    list.unshift({ name: '公司 VPN 网关', url: clean, lastSync: now })
    savedGateways.value = list.slice(0, 5)
    localStorage.setItem('vpn_desktop_gateways', JSON.stringify(savedGateways.value))
  }

  async function apiFetch<T>(path: string, init: RequestInit = {}, overrideServer?: string): Promise<T> {
    const base = (overrideServer || session.value?.serverUrl || defaultServerUrl.value).replace(/\/+$/, '')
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

  async function login(serverUrl: string, username: string, password: string) {
    cb.clearError()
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
            username,
            password,
            device_name: `${platform}-desktop`,
            platform,
          }),
        },
        serverUrl
      )

      const cleanUrl = serverUrl.replace(/\/+$/, '')
      const next: SessionState = {
        serverUrl: cleanUrl,
        jwt: res.jwt,
        sessionToken: res.session_token,
        username: res.user.username,
        displayName: res.user.display_name || res.user.username,
        syncedAt: formatNowShort(),
      }
      session.value = next
      defaultServerUrl.value = cleanUrl
      localStorage.setItem('vpn_desktop_server', cleanUrl)
      localStorage.setItem('vpn_desktop_session', JSON.stringify(next))
      saveGatewayHistory(cleanUrl)
      await loadMyVPNs()
    } finally {
      busy.value = false
    }
  }

  async function loadMyVPNs(showToast = false) {
    if (!session.value) return
    cb.clearError()
    try {
      const res = await apiFetch<{ items: VPNNode[] }>('/me/vpns')
      vpns.value = res.items || []
      session.value.syncedAt = formatNowShort()
      localStorage.setItem('vpn_desktop_session', JSON.stringify(session.value))
      saveGatewayHistory(session.value.serverUrl)
      if (selectedNodeIds.value.length === 0) {
        selectedNodeIds.value = vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)
      }
      if (showToast) cb.notify('已同步最新网关与环境状态')
    } catch (err: any) {
      cb.setError(err.message)
    }
  }

  function toggleNodeSelection(node: VPNNode) {
    if (connected.value || node.status !== 'connected') return
    const idx = selectedNodeIds.value.indexOf(node.id)
    if (idx >= 0) selectedNodeIds.value.splice(idx, 1)
    else selectedNodeIds.value.push(node.id)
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
    cb.clearError()
    busy.value = true
    try {
      if (connected.value) {
        if (isTauri.value) await invoke('stop_tunnel')
        connected.value = false
        cb.notify('已断开内核连接，系统网络已恢复')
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
      cb.notify(`已连接 ${res.matched_nodes} 个项目环境`)
    } catch (err: any) {
      cb.setError(err.message || '连接失败')
    } finally {
      busy.value = false
    }
  }

  function buildSubscribeUrl(nodeIds?: number[]): string {
    if (!session.value) return ''
    const base = session.value.serverUrl.replace(/\/+$/, '')
    const params = new URLSearchParams({ token: session.value.sessionToken })
    if (nodeIds && nodeIds.length > 0) params.set('nodes', nodeIds.join(','))
    return `${base}/api/v1/sub/clash?${params.toString()}`
  }

  async function openClashExport(singleNodeId?: number) {
    if (!session.value) return
    cb.clearError()
    const targetIds = singleNodeId
      ? [singleNodeId]
      : selectedNodeIds.value.length > 0
        ? selectedNodeIds.value
        : vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)

    if (targetIds.length === 0) {
      cb.setError('暂无在线的 VPN 环境可供导出')
      return
    }

    busy.value = true
    try {
      const res = await apiFetch<{
        verge_script: string
        yaml_snippet: string
        full_yaml?: string
        subscribe_url?: string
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
      cb.setError(err.message || '获取 Clash 配置失败')
    } finally {
      busy.value = false
    }
  }

  function importToClash(singleNodeId?: number) {
    if (!session.value) return
    cb.clearError()
    const targetIds = singleNodeId
      ? [singleNodeId]
      : selectedNodeIds.value.length > 0
        ? selectedNodeIds.value
        : vpns.value.filter((v) => v.status === 'connected').map((v) => v.id)

    if (targetIds.length === 0) {
      cb.setError('暂无在线的 VPN 环境可供导入 Clash')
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
    cb.notify('已尝试唤起本机 Clash 导入 MeshGate 订阅')
  }

  async function writeClashVergeScript() {
    if (!isTauri.value || !clashVergeScript.value) return
    cb.clearError()
    clashWriting.value = true
    try {
      const path = await invoke<string>('install_clash_verge_script', { script: clashVergeScript.value })
      cb.notify(`已写入 ${path}，请在 Clash Verge 重载配置`)
    } catch (err: any) {
      cb.setError(String(err || '写入 Clash Verge 脚本失败'))
    } finally {
      clashWriting.value = false
    }
  }

  function downloadClashFile(mode: 'verge' | 'yaml') {
    const isVerge = mode === 'verge'
    const content = isVerge ? clashVergeScript.value : clashFullYaml.value || clashYamlSnippet.value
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
    cb.notify(`已下载 ${filename}`)
  }

  async function logout() {
    if (connected.value) await toggleConnect()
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
    defaultServerUrl.value = url
    if (session.value && session.value.serverUrl !== url) {
      logout()
    }
  }

  async function restore() {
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
  }

  return {
    isTauri,
    session,
    savedGateways,
    defaultServerUrl,
    vpns,
    selectedNodeIds,
    accessMethod,
    tunnelMode,
    localPort,
    connected,
    busy,
    onlineCount,
    serverHost,
    clashVergeScript,
    clashYamlSnippet,
    clashFullYaml,
    clashSubscribeUrl,
    clashWriting,
    showClashModal,
    login,
    logout,
    loadMyVPNs,
    toggleNodeSelection,
    selectAllOnline,
    clearSelection,
    toggleConnect,
    buildSubscribeUrl,
    openClashExport,
    importToClash,
    writeClashVergeScript,
    downloadClashFile,
    switchGateway,
    restore,
  }
}
