import { computed, ref } from 'vue'
import { api } from '../api'
import type {
  AuditLog,
  CreateUserPayload,
  CreateVpnPayload,
  User,
  VPNNode,
} from '../types'

interface StoreCallbacks {
  notify: (msg: string) => void
  setError: (msg: string) => void
  clearError: () => void
}

export function useConsoleStore(cb: StoreCallbacks) {
  const currentUser = ref<User | null>(null)
  const vpns = ref<VPNNode[]>([])
  const users = ref<User[]>([])
  const audits = ref<AuditLog[]>([])
  const createdAgentToken = ref('')
  const loading = ref(false)
  const healthStatus = ref<'checking' | 'ok' | 'error'>('checking')

  const onlineVPNCount = computed(() => vpns.value.filter((v) => v.status === 'connected').length)
  const activeUserCount = computed(() => users.value.filter((u) => u.status === 'active').length)
  const dialEventCount = computed(() => audits.value.filter((a) => a.event_type === 'dial').length)
  const totalTrafficBytes = computed(() =>
    audits.value.reduce((acc, a) => acc + (a.bytes_up || 0) + (a.bytes_down || 0), 0)
  )

  async function probeHealth() {
    healthStatus.value = 'checking'
    try {
      const res = await fetch('/api/v1/me', { method: 'GET' })
      // 401 说明服务端正常在线并已启用鉴权；5xx/网络异常视为离线
      healthStatus.value = res.status < 500 ? 'ok' : 'error'
    } catch {
      healthStatus.value = 'error'
    }
  }

  async function refreshAll() {
    loading.value = true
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
      cb.setError(err.message || '加载数据失败')
    } finally {
      loading.value = false
    }
  }

  async function restoreSession() {
    if (!localStorage.getItem('vpn_manage_jwt')) return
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

  async function login(username: string, password: string) {
    cb.clearError()
    const res = await api.login(username, password)
    if (res.user.role !== 'admin') {
      throw new Error('管理后台仅限管理员账号登录，普通成员请使用桌面客户端')
    }
    localStorage.setItem('vpn_manage_jwt', res.jwt)
    currentUser.value = res.user
    await refreshAll()
  }

  async function logout() {
    try {
      await api.logout()
    } catch {
      // 忽略登出异常
    }
    localStorage.removeItem('vpn_manage_jwt')
    currentUser.value = null
    vpns.value = []
    users.value = []
    audits.value = []
  }

  async function createVPN(payload: CreateVpnPayload) {
    const res = await api.createVPN(payload)
    if (res.agent_token) {
      createdAgentToken.value = res.agent_token
    }
    cb.notify(`已创建节点「${payload.name}」`)
    await refreshAll()
  }

  async function toggleVPN(node: VPNNode) {
    try {
      if (node.status === 'connected') {
        await api.stopVPN(node.id)
        cb.notify(`已停止 ${node.name}`)
      } else {
        await api.startVPN(node.id)
        cb.notify(`已启动 ${node.name}`)
      }
      await refreshAll()
    } catch (err: any) {
      cb.setError(err.message)
      await refreshAll()
    }
  }

  async function deleteVPN(node: VPNNode): Promise<boolean> {
    if (!confirm(`确定删除 VPN 节点「${node.name}」吗？此操作不可撤销。`)) return false
    try {
      await api.deleteVPN(node.id)
      cb.notify(`已删除 ${node.name}`)
      await refreshAll()
      return true
    } catch (err: any) {
      cb.setError(err.message)
      return false
    }
  }

  async function fetchVPNLogs(nodeId: number): Promise<string> {
    const res = await api.getVPNLogs(nodeId)
    return res.logs || '(暂无日志输出)'
  }

  async function createUser(payload: CreateUserPayload) {
    await api.createUser(payload)
    cb.notify(`已创建成员 ${payload.username}`)
    await refreshAll()
  }

  async function toggleUserStatus(user: User) {
    const next = user.status === 'active' ? 'disabled' : 'active'
    try {
      await api.updateUserStatus(user.id, next)
      cb.notify(`已将 ${user.username} 设为${next === 'active' ? '正常' : '禁用'}`)
      await refreshAll()
    } catch (err: any) {
      cb.setError(err.message)
    }
  }

  async function savePermissions(user: User, nodeIds: number[]) {
    const res = await api.setUserPermissions(user.id, nodeIds)
    const kicked = res.kicked_connections > 0 ? `，已断开 ${res.kicked_connections} 条活跃连接` : ''
    cb.notify(`已保存 ${user.username} 的授权${kicked}`)
    await refreshAll()
  }

  return {
    currentUser,
    vpns,
    users,
    audits,
    createdAgentToken,
    loading,
    healthStatus,
    onlineVPNCount,
    activeUserCount,
    dialEventCount,
    totalTrafficBytes,
    probeHealth,
    refreshAll,
    restoreSession,
    login,
    logout,
    createVPN,
    toggleVPN,
    deleteVPN,
    fetchVPNLogs,
    createUser,
    toggleUserStatus,
    savePermissions,
  }
}
