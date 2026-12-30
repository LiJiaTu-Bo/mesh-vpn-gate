export function parseRules(jsonStr: string): string[] {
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
    openconnect: 'Cisco / OpenConnect',
    fortivpn: 'FortiVPN',
    easyconnect: 'EasyConnect',
    external_agent: 'aTrust / 外置 Agent',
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

export function formatNowShort(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
