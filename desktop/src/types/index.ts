export interface VPNNode {
  id: number
  name: string
  project_code: string
  driver_type: string
  runtime_mode: string
  route_rules_json: string
  status: string
}

export interface SessionState {
  serverUrl: string
  jwt: string
  sessionToken: string
  username: string
  displayName: string
  syncedAt: string
}

export interface SavedGateway {
  name: string
  url: string
  lastSync: string
}

export type ThemeMode = 'light' | 'dark'
export type DesktopView = 'overview' | 'access'
export type AccessMethod = 'builtin' | 'clash'
export type TunnelMode = 'proxy' | 'tun'
export type OverviewLayout = 'grid' | 'list'
export type StatusFilter = 'all' | 'connected' | 'stopped'
