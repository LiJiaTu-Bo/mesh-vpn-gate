export type { User, VPNNode, AuditLog, RouteRules, TrafficPoint } from '../api'

export type ConsoleTab = 'overview' | 'vpns' | 'users' | 'audits'
export type VpnStatusFilter = 'all' | 'connected' | 'stopped'
export type AuditEventFilter = 'all' | 'dial' | 'login' | 'admin_change' | 'logout'
export type ThemeMode = 'dark' | 'light'

export interface CreateVpnPayload {
  name: string
  project_code: string
  description: string
  driver_type: string
  runtime_mode: 'docker' | 'external'
  config_content: string
  internal_proxy_addr: string
  route_rules: {
    cidrs: string[]
    domains: string[]
  }
}

export interface CreateUserPayload {
  username: string
  password: string
  display_name: string
  role: string
}
