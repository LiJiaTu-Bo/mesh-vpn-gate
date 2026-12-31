import type { AuditLog, User } from '../types'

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

export function parseRulesGrouped(jsonStr: string): { cidrs: string[]; domains: string[] } {
  try {
    const parsed = JSON.parse(jsonStr || '{}')
    return {
      cidrs: Array.isArray(parsed.cidrs) ? parsed.cidrs : [],
      domains: Array.isArray(parsed.domains) ? parsed.domains : [],
    }
  } catch {
    return { cidrs: [], domains: [] }
  }
}

export function parseRulesList(jsonStr: string): string[] {
  const { cidrs, domains } = parseRulesGrouped(jsonStr)
  return [...cidrs, ...domains]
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
  if (status === 'connected' || status === 'running') return '运行中'
  if (status === 'stopped') return '已停止'
  if (status === 'error') return '异常'
  return status || '未知'
}

export function statusVariant(status: string): 'success' | 'danger' | 'neutral' {
  if (status === 'connected' || status === 'running') return 'success'
  if (status === 'error') return 'danger'
  return 'neutral'
}

export function auditEventLabel(eventType: string): string {
  const map: Record<string, string> = {
    dial: '流量转发',
    login: '登录认证',
    logout: '会话登出',
    admin_change: '权限/配置变更',
    vpn_start: '节点启动',
    vpn_stop: '节点停止',
    heartbeat: 'Agent 心跳',
  }
  return map[eventType] || eventType || '系统事件'
}

export function auditEventClass(eventType: string): string {
  if (eventType === 'dial') {
    return 'bg-[var(--intent-info-cyan-soft)] text-[var(--intent-info-cyan)] border-[var(--intent-info-cyan-border)]'
  }
  if (eventType === 'login') {
    return 'bg-[var(--intent-success-soft)] text-[var(--intent-success-text)] border-[var(--intent-success-border)]'
  }
  if (eventType === 'admin_change') {
    return 'bg-[var(--intent-info-purple-soft)] text-[var(--intent-info-purple)] border-[var(--intent-info-purple-border)]'
  }
  if (eventType === 'logout') {
    return 'bg-[var(--surface-subtle)] text-[var(--ink-muted)] border-[var(--border-default)]'
  }
  return 'bg-[var(--intent-warning-soft)] text-[var(--intent-warning-text)] border-[var(--intent-warning-border)]'
}

export function auditEventDotColor(eventType: string): string {
  if (eventType === 'dial') return 'bg-[var(--intent-info-cyan)]'
  if (eventType === 'login') return 'bg-[var(--intent-success)]'
  if (eventType === 'admin_change') return 'bg-[var(--intent-info-purple)]'
  if (eventType === 'logout') return 'bg-[var(--ink-subtle)]'
  return 'bg-[var(--intent-warning)]'
}

export function auditSummary(log: AuditLog): string {
  if (log.event_type === 'dial') {
    return log.vpn_name ? `经 ${log.vpn_name} 转发连接` : '经网关转发连接'
  }
  if (log.event_type === 'login') return '成功登录控制台/客户端'
  if (log.event_type === 'logout') return '退出会话并释放隧道'
  if (log.event_type === 'admin_change') {
    return log.vpn_name ? `变更节点「${log.vpn_name}」相关权限或配置` : '执行管理或权限变更'
  }
  return log.vpn_name ? `${auditEventLabel(log.event_type)} · ${log.vpn_name}` : auditEventLabel(log.event_type)
}

export function userInitial(u: Pick<User, 'display_name' | 'username'>): string {
  const label = (u.display_name || u.username || 'U').trim()
  return label.slice(0, 1).toUpperCase()
}

export function formatTime(iso: string): string {
  return formatDateTime(iso)
}

export function formatDateTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso || '—'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function timeAgo(iso?: string): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  const diffSec = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000))
  if (diffSec < 60) return `${diffSec} 秒前`
  const diffMin = Math.floor(diffSec / 60)
  if (diffMin < 60) return `${diffMin} 分钟前`
  const diffHour = Math.floor(diffMin / 60)
  if (diffHour < 24) return `${diffHour} 小时前`
  return `${Math.floor(diffHour / 24)} 天前`
}

export function exportAuditsCsv(rows: AuditLog[], filename = 'meshgate-audit-logs.csv'): void {
  const header = ['时间', '用户', '事件类型', '详情', '节点', '目标地址', '上行字节', '下行字节', '客户端IP']
  const escapeCell = (val: string | number) => {
    const str = String(val ?? '')
    return `"${str.replace(/"/g, '""')}"`
  }
  const lines = [
    header.map(escapeCell).join(','),
    ...rows.map((r) =>
      [
        formatDateTime(r.created_at),
        r.username || 'system',
        auditEventLabel(r.event_type),
        auditSummary(r),
        r.vpn_name || '',
        r.target_addr || '',
        r.bytes_up || 0,
        r.bytes_down || 0,
        r.client_ip || '',
      ]
        .map(escapeCell)
        .join(',')
    ),
  ]
  const blob = new Blob([`\uFEFF${lines.join('\r\n')}`], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
