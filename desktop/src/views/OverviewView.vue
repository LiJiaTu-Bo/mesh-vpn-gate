<script setup lang="ts">
import { computed } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { AccessMethod, TunnelMode, VPNNode } from '../types'
import { driverLabel, parseRulesGrouped } from '../utils/format'

const props = defineProps<{
  vpns: VPNNode[]
  connected: boolean
  busy: boolean
  tunnelMode: TunnelMode
  accessMethod: AccessMethod
  localPort: number
  selectedCount: number
  onlineCount: number
}>()

const emit = defineEmits<{
  'update:tunnelMode': [mode: TunnelMode]
  'toggle-connect': []
  'open-access': []
  select: [node: VPNNode]
  notify: [msg: string]
}>()

const canConnect = computed(() => props.connected || props.onlineCount > 0)

const rulesSummary = computed(() => {
  const cidrSet = new Set<string>()
  const domainSet = new Set<string>()
  for (const node of props.vpns) {
    const g = parseRulesGrouped(node.route_rules_json)
    g.cidrs.forEach((c) => cidrSet.add(c))
    g.domains.forEach((d) => domainSet.add(d))
  }
  const cidrs = Array.from(cidrSet)
  const domains = Array.from(domainSet)
  return {
    cidrCount: cidrs.length,
    domainCount: domains.length,
    preview: [
      ...cidrs.slice(0, 2).map((label) => ({ label, kind: 'cidr' as const })),
      ...domains.slice(0, 1).map((label) => ({ label, kind: 'domain' as const })),
    ],
  }
})
</script>

<template>
  <section class="space-y-4">
    <!-- 主连接控制卡 -->
    <div
      :class="connected ? 'border-[var(--intent-success-border)]' : 'border-[var(--border-subtle)]'"
      class="panel p-5 sm:p-6 relative overflow-hidden"
    >
      <span
        v-if="connected"
        class="absolute left-0 top-5 bottom-5 w-[3px] rounded-r bg-[var(--intent-success)]"
        aria-hidden="true"
      ></span>

      <div class="flex flex-col md:flex-row items-center gap-6">
        <!-- 左：104px 圆形电源主开关 -->
        <button
          role="switch"
          :aria-checked="connected"
          :disabled="busy || !canConnect"
          @click="emit('toggle-connect')"
          :title="!canConnect ? '暂无在线节点可连接' : connected ? '断开连接' : '启动连接'"
          :class="
            connected
              ? 'bg-gradient-to-br from-[#10B981] to-[#059669] text-white shadow-[0_0_0_8px_rgba(16,185,129,0.14),0_12px_28px_-8px_rgba(16,185,129,0.55)]'
              : canConnect
                ? 'bg-[var(--surface-subtle)] border-2 border-[var(--border-default)] text-[var(--ink-primary)] hover:border-[var(--intent-primary)] hover:text-[var(--intent-primary-text)]'
                : 'bg-[var(--surface-subtle)] border-2 border-[var(--border-subtle)] text-[var(--ink-subtle)]'
          "
          class="w-[104px] h-[104px] rounded-full shrink-0 flex flex-col items-center justify-center gap-1 transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <svg v-if="busy" class="w-8 h-8 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2.2" class="opacity-25" />
            <path d="M21 12a9 9 0 00-9-9" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" />
          </svg>
          <svg v-else class="w-8 h-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path stroke-linecap="round" d="M12 3v8" />
            <path stroke-linecap="round" d="M6.8 6.8a7.5 7.5 0 1010.4 0" />
          </svg>
          <span class="font-mono-code text-[10px] font-bold tracking-wider">
            {{ busy ? 'WAIT' : connected ? 'ON' : 'OFF' }}
          </span>
        </button>

        <!-- 中：连接状态与监听信息 -->
        <div class="flex-1 min-w-0 text-center md:text-left space-y-2">
          <div class="flex items-center justify-center md:justify-start gap-2.5 flex-wrap">
            <span
              :class="
                connected
                  ? 'status-dot-live'
                  : accessMethod === 'clash'
                    ? 'bg-[var(--intent-primary)]'
                    : 'bg-[var(--ink-subtle)]'
              "
              class="w-2.5 h-2.5 rounded-full shrink-0"
            ></span>
            <h2 class="text-[22px] font-bold tracking-tight text-[var(--ink-primary)]">
              {{ connected ? '已连接' : accessMethod === 'clash' ? 'Clash 共存待命' : '未连接' }}
            </h2>
            <span
              :class="
                connected
                  ? 'bg-[var(--intent-success-soft)] border-[var(--intent-success-border)] text-[var(--intent-success-text)]'
                  : onlineCount > 0
                    ? 'bg-[var(--intent-primary-soft)] border-[var(--intent-primary-border)] text-[var(--intent-primary-text)]'
                    : 'bg-[var(--surface-subtle)] border-[var(--border-subtle)] text-[var(--ink-muted)]'
              "
              class="px-2 py-0.5 rounded-full border text-[10.5px] font-mono-code font-semibold"
            >
              {{ connected ? 'HEALTHY' : onlineCount > 0 ? 'READY' : 'STANDBY' }}
            </span>
          </div>

          <div class="flex items-center justify-center md:justify-start gap-2.5 text-xs font-mono-code text-[var(--ink-muted)] flex-wrap">
            <span>本地监听 <strong class="text-[var(--ink-primary)] font-semibold">127.0.0.1:{{ localPort }}</strong></span>
            <span class="text-[var(--border-strong)]">|</span>
            <span>{{ tunnelMode === 'proxy' ? 'Proxy 系统代理' : 'TUN 虚拟网卡' }}</span>
            <span class="text-[var(--border-strong)]">|</span>
            <span>已选 {{ selectedCount }} / 在线 {{ onlineCount }}</span>
          </div>

          <div class="text-[11.5px] text-[var(--ink-subtle)]">
            {{
              connected
                ? tunnelMode === 'proxy'
                  ? '系统代理已自动配置，退出客户端时将自动恢复。'
                  : 'TUN 虚拟网卡已创建，命中规则的流量经统一网关转发。'
                : accessMethod === 'clash'
                  ? '当前为外部 Clash 共存模式，可前往「网络接入」一键导入或写入扩展脚本。'
                  : '点击左侧电源按钮启动内置 sing-box 内核接管。'
            }}
          </div>
        </div>

        <!-- 右：Proxy / TUN 切换 -->
        <div class="flex flex-col items-center md:items-end gap-2 shrink-0">
          <div class="seg-track flex items-center gap-0.5 text-xs">
            <button
              @click="emit('update:tunnelMode', 'proxy')"
              :disabled="connected"
              :class="tunnelMode === 'proxy' ? 'seg-item-active !bg-[var(--intent-primary)] !text-white !border-transparent' : 'seg-item'"
              class="px-3 py-1.5 cursor-pointer disabled:opacity-60 whitespace-nowrap"
            >
              Proxy 代理
            </button>
            <button
              @click="emit('update:tunnelMode', 'tun')"
              :disabled="connected"
              :class="tunnelMode === 'tun' ? 'seg-item-active !bg-[var(--intent-primary)] !text-white !border-transparent' : 'seg-item'"
              class="px-3 py-1.5 cursor-pointer disabled:opacity-60 whitespace-nowrap"
            >
              TUN 网卡
            </button>
          </div>
          <span class="text-[10.5px] text-[var(--ink-subtle)]">
            {{ connected ? '断开连接后可切换模式' : '选择内置内核接管方式' }}
          </span>
        </div>
      </div>
    </div>

    <!-- 我的项目节点网格 -->
    <div class="space-y-3">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <h3 class="text-[13.5px] font-semibold text-[var(--ink-primary)]">我的项目节点</h3>
          <span class="px-2 py-0.5 rounded-full bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[10.5px] font-semibold text-[var(--ink-secondary)]">
            已选 {{ selectedCount }} / 在线 {{ onlineCount }}
          </span>
        </div>

        <button @click="emit('open-access')" class="btn-ghost h-[30px] px-3 text-xs cursor-pointer">
          管理节点
        </button>
      </div>

      <div v-if="vpns.length === 0" class="panel p-8 text-center space-y-2">
        <div class="text-[13px] font-semibold text-[var(--ink-primary)]">暂未分配任何 VPN 节点</div>
        <p class="text-xs text-[var(--ink-muted)]">请联系管理员在 Web 控制台分配节点权限，同步后即可在此一键接入。</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <div
          v-for="node in vpns"
          :key="node.id"
          @click="emit('select', node)"
          class="subcard p-4 space-y-3 cursor-pointer"
        >
          <div class="flex items-start justify-between gap-2.5">
            <div class="flex items-center gap-3 min-w-0">
              <ProtocolIcon :driver="node.driver_type" />
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span class="font-semibold text-[13px] text-[var(--ink-primary)] truncate">{{ node.name }}</span>
                  <span
                    v-if="node.project_code"
                    class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[10px] text-[var(--ink-subtle)]"
                  >
                    {{ node.project_code }}
                  </span>
                </div>
                <div class="flex items-center gap-1.5 mt-0.5">
                  <span class="text-[11px] text-[var(--ink-subtle)] truncate">{{ driverLabel(node.driver_type) }}</span>
                  <span v-if="node.runtime_mode === 'external'" class="badge-agent">外置</span>
                </div>
              </div>
            </div>

            <StatusBadge
              :variant="node.status === 'connected' ? 'success' : 'neutral'"
              :label="node.status === 'connected' ? '在线' : '已停止'"
              :live="node.status === 'connected'"
            />
          </div>

          <div class="flex items-center justify-between gap-2 pt-2.5 border-t border-[var(--border-subtle)]">
            <div class="flex items-center gap-1.5 min-w-0 overflow-hidden">
              <span
                v-for="c in parseRulesGrouped(node.route_rules_json).cidrs.slice(0, 1)"
                :key="`c-${c}`"
                class="rule-chip rule-chip-cidr truncate max-w-[140px]"
              >
                {{ c }}
              </span>
              <span
                v-for="d in parseRulesGrouped(node.route_rules_json).domains.slice(0, 1)"
                :key="`d-${d}`"
                class="rule-chip rule-chip-domain truncate max-w-[140px]"
              >
                {{ d }}
              </span>
              <span
                v-if="parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length === 0"
                class="text-[11px] text-[var(--ink-subtle)]"
              >
                未配置分流规则
              </span>
            </div>
            <span class="font-mono-code text-[11px] text-[var(--ink-subtle)] shrink-0">
              {{ parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length }} 条规则
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 分流规则摘要条 -->
    <div class="panel px-4 py-3 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5 flex-wrap min-w-0">
        <span class="w-7 h-7 rounded-lg bg-[var(--intent-primary-soft)] text-[var(--intent-primary-text)] flex items-center justify-center shrink-0">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 3v12m0 0a3 3 0 103 3M6 15a3 3 0 013-3h6a3 3 0 003-3V3" />
          </svg>
        </span>
        <span class="text-xs text-[var(--ink-secondary)]">
          分流规则：<strong class="font-mono-code text-[var(--ink-primary)]">{{ rulesSummary.cidrCount }}</strong> 条 CIDR ·
          <strong class="font-mono-code text-[var(--ink-primary)]">{{ rulesSummary.domainCount }}</strong> 个域名后缀 · 未命中流量默认直连
        </span>
        <div class="hidden lg:flex items-center gap-1.5">
          <span
            v-for="p in rulesSummary.preview"
            :key="p.label"
            :class="p.kind === 'cidr' ? 'rule-chip rule-chip-cidr' : 'rule-chip rule-chip-domain'"
          >
            {{ p.label }}
          </span>
        </div>
      </div>

      <button @click="emit('open-access')" class="text-xs font-medium text-[var(--intent-primary-text)] hover:underline cursor-pointer shrink-0">
        查看规则 →
      </button>
    </div>
  </section>
</template>
