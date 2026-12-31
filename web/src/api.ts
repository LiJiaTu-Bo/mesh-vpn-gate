export interface User {
  id: number
  username: string
  display_name: string
  role: 'admin' | 'user'
  status: 'active' | 'disabled'
  vpn_node_ids?: number[]
  created_at: string
}

export interface RouteRules {
  cidrs: string[]
  domains: string[]
}

export interface VPNNode {
  id: number
  name: string
  project_code: string
  description: string
  driver_type: string
  runtime_mode: 'docker' | 'external'
  container_id: string
  internal_proxy_addr: string
  route_rules_json: string
  status: string
  last_error: string
  last_heartbeat_at?: string
}

export interface AuditLog {
  id: number
  user_id: number
  username: string
  vpn_node_id: number
  vpn_name: string
  event_type: string
  target_addr: string
  bytes_up: number
  bytes_down: number
  client_ip: string
  created_at: string
}

export interface TrafficPoint {
  ts: string
  label: string
  bytes_up: number
  bytes_down: number
}

const API_BASE = import.meta.env.VITE_API_BASE || '/api/v1'

function getToken(): string {
  return localStorage.getItem('vpn_manage_jwt') || ''
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string>),
  }
  const token = getToken()
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `请求失败 (${res.status})`)
  }
  return data as T
}

export const api = {
  login(username: string, password: string) {
    return request<{ jwt: string; session_token: string; user: User }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password, device_name: 'Web Admin', platform: 'web' }),
    })
  },
  logout() {
    return request<{ ok: boolean }>('/auth/logout', { method: 'POST' })
  },
  me() {
    return request<{ user: User }>('/me')
  },
  listVPNs() {
    return request<{ items: VPNNode[] }>('/admin/vpns')
  },
  createVPN(payload: {
    name: string
    project_code: string
    description: string
    driver_type: string
    runtime_mode: 'docker' | 'external'
    config_content: string
    internal_proxy_addr: string
    route_rules: RouteRules
  }) {
    return request<{ item: VPNNode; agent_token?: string }>('/admin/vpns', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
  },
  deleteVPN(id: number) {
    return request<{ ok: boolean }>(`/admin/vpns/${id}`, { method: 'DELETE' })
  },
  startVPN(id: number) {
    return request<{ item: VPNNode }>(`/admin/vpns/${id}/start`, { method: 'POST' })
  },
  stopVPN(id: number) {
    return request<{ item: VPNNode }>(`/admin/vpns/${id}/stop`, { method: 'POST' })
  },
  getVPNLogs(id: number) {
    return request<{ logs: string }>(`/admin/vpns/${id}/logs`)
  },
  listUsers() {
    return request<{ items: User[] }>('/admin/users')
  },
  createUser(payload: { username: string; password: string; display_name: string; role: string }) {
    return request<{ item: User }>('/admin/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
  },
  updateUserStatus(id: number, status: 'active' | 'disabled') {
    return request<{ item: User }>(`/admin/users/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ status }),
    })
  },
  setUserPermissions(id: number, vpn_node_ids: number[]) {
    return request<{ ok: boolean; kicked_connections: number }>(`/admin/users/${id}/permissions`, {
      method: 'PUT',
      body: JSON.stringify({ vpn_node_ids }),
    })
  },
  listAuditLogs() {
    return request<{ items: AuditLog[] }>('/admin/audit-logs')
  },
  getTrafficSeries(range: '1h' | '24h' | '7d') {
    return request<{ items: TrafficPoint[] }>(`/admin/metrics/traffic?range=${range}`)
  },
}
