import type { User } from '../types'

export function formatBytes(bytes: number): string {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let value = bytes
  while (value >= 1024 && i < units.length - 1) {
    value /= 1024
    i++
  }
  return `${value.toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

export function parseRulesList(jsonStr: string): string[] {
  try {
    const parsed = JSON.parse(jsonStr || '{}')
    return [...(parsed.cidrs || []), ...(parsed.domains || [])]
  } catch {
    return []
  }
}

export function driverLabel(driver: string): string {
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

export function driverToneClass(driver: string): string {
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

export function statusText(status: string): string {
  if (status === 'connected') return '已连接'
  if (status === 'stopped') return '已停止'
  if (status === 'error') return '异常'
  return status
}

export function statusVariant(status: string): 'success' | 'danger' | 'neutral' {
  if (status === 'connected') return 'success'
  if (status === 'error') return 'danger'
  return 'neutral'
}

export function auditEventClass(eventType: string): string {
  if (eventType === 'dial') {
    return 'bg-[var(--intent-primary-soft)] text-[var(--intent-primary-text)] border-[var(--intent-primary-border)]'
  }
  if (eventType === 'login') {
    return 'bg-[var(--intent-success-soft)] text-[var(--intent-success-text)] border-[var(--intent-success-border)]'
  }
  return 'bg-[var(--intent-warning-soft)] text-[var(--intent-warning-text)] border-[var(--intent-warning-border)]'
}

export function userInitial(u: Pick<User, 'display_name' | 'username'>): string {
  const label = (u.display_name || u.username || 'U').trim()
  return label.slice(0, 1).toUpperCase()
}

export function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('zh-CN', { hour12: false })
}
