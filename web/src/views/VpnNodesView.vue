<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { AuditLog, VPNNode, VpnStatusFilter } from '../types'
import {
  driverLabel,
  formatBytes,
  parseRulesGrouped,
  statusText,
  statusVariant,
  timeAgo,
} from '../utils/format'

const props = defineProps<{
  vpns: VPNNode[]
  audits?: AuditLog[]
  selectedNodeId?: number | null
  initialSearch?: string
}>()

const emit = defineEmits<{
  create: []
  select: [node: VPNNode]
  toggle: [node: VPNNode]
  copy: [text: string, label: string]
}>()

const search = ref(props.initialSearch || '')
const statusFilter = ref<VpnStatusFilter>('all')

watch(
  () => props.initialSearch,
  (val) => {
    if (typeof val === 'string' && val) {
      search.value = val
    }
  }
)

const isRunning = (s: string) => s === 'connected' || s === 'running'

const counts = computed(() => ({
  all: props.vpns.length,
  connected: props.vpns.filter((v) => isRunning(v.status)).length,
  stopped: props.vpns.filter((v) => !isRunning(v.status)).length,
}))

const trafficByNode = computed(() => {
  const map = new Map<number, { up: number; down: number }>()
  for (const a of props.audits || []) {
    if (!a.vpn_node_id) continue
    const cur = map.get(a.vpn_node_id) || { up: 0, down: 0 }
    cur.up += a.bytes_up || 0
    cur.down += a.bytes_down || 0
    map.set(a.vpn_node_id, cur)
  }
  return map
})

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return props.vpns.filter((n) => {
    const okStatus =
      statusFilter.value === 'all' ||
      (statusFilter.value === 'connected' ? isRunning(n.status) : !isRunning(n.status))
    const okQuery =
      !q ||
      n.name.toLowerCase().includes(q) ||
      (n.project_code || '').toLowerCase().includes(q) ||
      n.driver_type.toLowerCase().includes(q)
    return okStatus && okQuery
  })
})

function copyGateway() {
  emit('copy', `${window.location.hostname}:10800`, '已复制统一网关地址')
}

function ruleChips(jsonStr: string): Array<{ label: string; kind: 'cidr' | 'domain' }> {
  const { cidrs, domains } = parseRulesGrouped(jsonStr)
  return [
    ...cidrs.map((label) => ({ label, kind: 'cidr' as const })),
    ...domains.map((label) => ({ label, kind: 'domain' as const })),
  ]
}
</script>

<template>
  <section class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1 min-w-[260px]">
        <div class="relative w-full max-w-[260px]">
          <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path stroke-linecap="round" d="M20 20l-3.5-3.5" />
          </svg>
          <input
            v-model="search"
            type="search"
            aria-label="搜索 VPN 节点"
            placeholder="搜索名称、代号或协议…"
            class="field-control w-full h-[34px] pl-8 pr-3 text-xs"
          />
        </div>

        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button
            @click="statusFilter = 'all'"
            :class="statusFilter === 'all' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            全部 <span class="font-mono-code opacity-75">{{ counts.all }}</span>
          </button>
          <button
            @click="statusFilter = 'connected'"
            :class="statusFilter === 'connected' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            运行中 <span class="font-mono-code opacity-75">{{ counts.connected }}</span>
          </button>
          <button
            @click="statusFilter = 'stopped'"
            :class="statusFilter === 'stopped' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            已停止 <span class="font-mono-code opacity-75">{{ counts.stopped }}</span>
          </button>
        </div>

        <span class="text-xs text-[var(--ink-subtle)] font-mono-code">
          显示 {{ filtered.length }} / 共 {{ vpns.length }}
        </span>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          @click="copyGateway"
          class="btn-ghost h-[34px] px-3 text-xs font-medium whitespace-nowrap cursor-pointer"
        >
          复制网关
        </button>
        <button
          @click="emit('create')"
          class="btn-brand h-[34px] px-3.5 text-xs font-semibold whitespace-nowrap cursor-pointer inline-flex items-center gap-1.5"
        >
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
            <path stroke-linecap="round" d="M12 5v14M5 12h14" />
          </svg>
          <span>新增节点</span>
        </button>
      </div>
    </div>

    <div class="panel overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-2.5">节点</th>
            <th class="px-4 py-2.5">协议与运行</th>
            <th class="px-4 py-2.5">状态</th>
            <th class="px-4 py-2.5">路由规则</th>
            <th class="px-4 py-2.5">内部出口</th>
            <th class="px-4 py-2.5">流量</th>
            <th class="px-4 py-2.5 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
          <tr v-if="filtered.length === 0">
            <td colspan="7" class="px-4 py-14 text-center">
              <div class="text-xs font-medium text-[var(--ink-secondary)]">暂无匹配的 VPN 节点</div>
              <div class="text-[11px] text-[var(--ink-subtle)] mt-1">可调整筛选条件或点击右上角「新增节点」</div>
            </td>
          </tr>
          <tr
            v-for="node in filtered"
            :key="node.id"
            @click="emit('select', node)"
            :class="selectedNodeId === node.id ? 'bg-[var(--intent-primary-soft)]' : 'row-hover'"
            class="cursor-pointer transition-colors"
          >
            <td class="px-4 py-3">
              <div class="flex items-center gap-3 min-w-0">
                <ProtocolIcon :driver="node.driver_type" />
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="font-semibold text-[13px] text-[var(--ink-primary)] truncate" :title="node.description || node.name">
                      {{ node.name }}
                    </span>
                    <span
                      v-if="node.project_code"
                      class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[10px] text-[var(--ink-muted)] shrink-0"
                    >
                      {{ node.project_code }}
                    </span>
                  </div>
                  <div v-if="node.description" class="text-[11px] text-[var(--ink-subtle)] truncate max-w-[220px]">
                    {{ node.description }}
                  </div>
                </div>
              </div>
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="text-[var(--ink-primary)] font-medium">{{ driverLabel(node.driver_type) }}</div>
              <div class="mt-0.5">
                <span v-if="node.runtime_mode === 'external'" class="badge-agent">外置 Agent</span>
                <span v-else class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">
                  vpn-manage/{{ node.driver_type }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="flex flex-col items-start gap-1">
                <StatusBadge
                  :variant="statusVariant(node.status)"
                  :label="statusText(node.status)"
                  :live="isRunning(node.status)"
                />
                <span
                  v-if="node.runtime_mode === 'external' && node.last_heartbeat_at"
                  class="text-[10px] font-mono-code text-[var(--ink-subtle)]"
                >
                  心跳 {{ timeAgo(node.last_heartbeat_at) }}
                </span>
                <span
                  v-else-if="node.last_error"
                  :title="node.last_error"
                  class="text-[10px] text-[var(--intent-danger-text)] max-w-[140px] truncate"
                >
                  {{ node.last_error }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3">
              <div class="flex flex-wrap gap-1 max-w-[240px]">
                <span
                  v-for="chip in ruleChips(node.route_rules_json).slice(0, 2)"
                  :key="chip.label"
                  :class="chip.kind === 'cidr' ? 'rule-chip rule-chip-cidr' : 'rule-chip rule-chip-domain'"
                >
                  {{ chip.label }}
                </span>
                <span
                  v-if="ruleChips(node.route_rules_json).length > 2"
                  class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] text-[10.5px] font-mono-code text-[var(--ink-subtle)]"
                >
                  +{{ ruleChips(node.route_rules_json).length - 2 }}
                </span>
                <span v-if="ruleChips(node.route_rules_json).length === 0" class="text-[var(--ink-subtle)]">
                  未配置
                </span>
              </div>
            </td>
            <td class="px-4 py-3 font-mono-code whitespace-nowrap" @click.stop>
              <button
                v-if="node.internal_proxy_addr"
                @click="emit('copy', node.internal_proxy_addr, '已复制内部出口地址')"
                class="text-[var(--ink-secondary)] hover:text-[var(--intent-primary-text)] cursor-pointer"
                title="点击复制"
              >
                {{ node.internal_proxy_addr }}
              </button>
              <span v-else class="text-[var(--ink-subtle)]">等待上报</span>
            </td>
            <td class="px-4 py-3 whitespace-nowrap font-mono-code text-[11px]">
              <template v-if="trafficByNode.get(node.id)">
                <div class="flex flex-col gap-0.5 min-w-[78px]">
                  <span class="text-[var(--ink-secondary)]">
                    {{ formatBytes((trafficByNode.get(node.id)?.up || 0) + (trafficByNode.get(node.id)?.down || 0)) }}
                  </span>
                  <div class="w-16 h-1.5 rounded-full bg-[var(--surface-subtle)] overflow-hidden flex">
                    <div
                      class="h-full bg-[#3B82F6]"
                      :style="{
                        width: `${Math.round(((trafficByNode.get(node.id)?.up || 0) / Math.max(1, (trafficByNode.get(node.id)?.up || 0) + (trafficByNode.get(node.id)?.down || 0))) * 100)}%`,
                      }"
                    ></div>
                    <div class="h-full bg-[#10B981] flex-1"></div>
                  </div>
                </div>
              </template>
              <span v-else class="text-[var(--ink-subtle)]">—</span>
            </td>
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-1.5" @click.stop>
              <button
                @click="emit('toggle', node)"
                :class="isRunning(node.status) ? 'btn-danger' : 'btn-primary'"
                class="h-[28px] px-2.5 text-xs font-medium cursor-pointer"
              >
                {{ isRunning(node.status) ? '停止' : '启动' }}
              </button>
              <button @click="emit('select', node)" class="btn-ghost h-[28px] px-2.5 text-xs cursor-pointer">
                日志
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
