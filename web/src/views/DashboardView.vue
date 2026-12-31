<script setup lang="ts">
import { computed } from 'vue'
import TrafficChart from '../components/dashboard/TrafficChart.vue'
import MeshTopology from '../components/dashboard/MeshTopology.vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { AuditLog, ConsoleTab, VPNNode } from '../types'
import {
  auditEventDotColor,
  auditSummary,
  driverLabel,
  formatBytes,
  statusText,
  statusVariant,
  timeAgo,
} from '../utils/format'

const props = defineProps<{
  vpns: VPNNode[]
  audits: AuditLog[]
  onlineVPNCount: number
  totalVPNCount: number
  activeUserCount: number
  totalUserCount: number
  dialEventCount: number
  totalTrafficBytes: number
}>()

const emit = defineEmits<{
  navigate: [tab: ConsoleTab]
  'select-node': [node: VPNNode]
}>()

const totalUp = computed(() => props.audits.reduce((s, a) => s + (a.bytes_up || 0), 0))
const totalDown = computed(() => props.audits.reduce((s, a) => s + (a.bytes_down || 0), 0))

const nodeTrafficMap = computed(() => {
  const map = new Map<number, number>()
  for (const a of props.audits) {
    if (!a.vpn_node_id) continue
    map.set(a.vpn_node_id, (map.get(a.vpn_node_id) || 0) + (a.bytes_up || 0) + (a.bytes_down || 0))
  }
  return map
})

const recentAudits = computed(() => props.audits.slice(0, 6))
const topNodes = computed(() => props.vpns.slice(0, 6))
</script>

<template>
  <section class="space-y-4">
    <!-- 第 1 行：KPI 4 卡 -->
    <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      <div class="panel p-4 sm:p-5 flex flex-col justify-between gap-2.5">
        <div class="flex items-center justify-between text-xs text-[var(--ink-muted)]">
          <span>在线节点</span>
          <span class="w-7 h-7 rounded-lg bg-[var(--intent-success-soft)] text-[var(--intent-success-text)] flex items-center justify-center">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <rect x="3" y="4" width="18" height="6" rx="1.5" />
              <rect x="3" y="14" width="18" height="6" rx="1.5" />
            </svg>
          </span>
        </div>
        <div class="flex items-baseline gap-1.5 font-mono-code">
          <span class="w-2 h-2 rounded-full status-dot-live mr-0.5 self-center" v-if="onlineVPNCount > 0"></span>
          <span class="text-[24px] font-bold leading-none text-[var(--intent-success-text)]">{{ onlineVPNCount }}</span>
          <span class="text-sm text-[var(--ink-subtle)]">/ {{ totalVPNCount }}</span>
        </div>
        <div class="text-[11px] text-[var(--ink-subtle)]">容器与外置 Agent 合计</div>
      </div>

      <div class="panel p-4 sm:p-5 flex flex-col justify-between gap-2.5">
        <div class="flex items-center justify-between text-xs text-[var(--ink-muted)]">
          <span>活跃成员</span>
          <span class="w-7 h-7 rounded-lg bg-[var(--intent-primary-soft)] text-[var(--intent-primary-text)] flex items-center justify-center">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <circle cx="9.5" cy="7.5" r="3" />
              <path stroke-linecap="round" d="M16 19v-1a4 4 0 00-4-4H7a4 4 0 00-4 4v1" />
            </svg>
          </span>
        </div>
        <div class="flex items-baseline gap-1.5 font-mono-code">
          <span class="text-[24px] font-bold leading-none text-[var(--ink-primary)]">{{ activeUserCount }}</span>
          <span class="text-sm text-[var(--ink-subtle)]">/ {{ totalUserCount }}</span>
        </div>
        <div class="text-[11px] text-[var(--ink-subtle)]">已启用 RBAC 访问权限</div>
      </div>

      <div class="panel p-4 sm:p-5 flex flex-col justify-between gap-2.5">
        <div class="flex items-center justify-between text-xs text-[var(--ink-muted)]">
          <span>拨号事件</span>
          <span class="w-7 h-7 rounded-lg bg-[var(--intent-info-cyan-soft)] text-[var(--intent-info-cyan)] flex items-center justify-center">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
            </svg>
          </span>
        </div>
        <div class="font-mono-code text-[24px] font-bold leading-none text-[var(--ink-primary)]">{{ dialEventCount }}</div>
        <div class="text-[11px] text-[var(--ink-subtle)]">审计记录累计转发连接</div>
      </div>

      <div class="panel p-4 sm:p-5 flex flex-col justify-between gap-2.5">
        <div class="flex items-center justify-between text-xs text-[var(--ink-muted)]">
          <span>累计流量</span>
          <span class="w-7 h-7 rounded-lg bg-[var(--intent-info-purple-soft)] text-[var(--intent-info-purple)] flex items-center justify-center">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M7 16V4m0 0L3 8m4-4l4 4M17 8v12m0 0l4-4m-4 4l-4-4" />
            </svg>
          </span>
        </div>
        <div class="font-mono-code text-[24px] font-bold leading-none text-[var(--ink-primary)]">
          {{ formatBytes(totalTrafficBytes) }}
        </div>
        <div class="text-[11px] font-mono-code text-[var(--ink-subtle)]">
          ↑ {{ formatBytes(totalUp) }} / ↓ {{ formatBytes(totalDown) }}
        </div>
      </div>
    </div>

    <!-- 第 2 行：流量图 + 拓扑 -->
    <div class="grid grid-cols-1 xl:grid-cols-3 gap-4">
      <div class="xl:col-span-2 min-w-0">
        <TrafficChart :audits="audits" />
      </div>
      <div class="min-w-0">
        <MeshTopology :vpns="vpns" @select="(n) => emit('select-node', n)" />
      </div>
    </div>

    <!-- 第 3 行：节点实时状态 + 最新审计事件 -->
    <div class="grid grid-cols-1 xl:grid-cols-3 gap-4">
      <div class="xl:col-span-2 panel overflow-hidden flex flex-col">
        <div class="px-5 py-3.5 border-b border-[var(--border-subtle)] flex items-center justify-between gap-2">
          <h2 class="text-[13.5px] font-semibold text-[var(--ink-primary)]">节点实时状态</h2>
          <button
            @click="emit('navigate', 'vpns')"
            class="text-xs text-[var(--intent-primary-text)] hover:underline cursor-pointer"
          >
            查看全部 →
          </button>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse text-xs">
            <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
              <tr>
                <th class="px-4 py-2.5">节点</th>
                <th class="px-4 py-2.5">协议</th>
                <th class="px-4 py-2.5">状态</th>
                <th class="px-4 py-2.5">内部出口</th>
                <th class="px-4 py-2.5 text-right">流量</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--border-subtle)]">
              <tr v-if="topNodes.length === 0">
                <td colspan="5" class="px-4 py-10 text-center text-[var(--ink-subtle)]">暂无 VPN 节点</td>
              </tr>
              <tr
                v-for="node in topNodes"
                :key="node.id"
                @click="emit('select-node', node)"
                class="row-hover cursor-pointer"
              >
                <td class="px-4 py-2.5">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <ProtocolIcon :driver="node.driver_type" />
                    <div class="min-w-0">
                      <div class="font-medium text-[var(--ink-primary)] truncate">{{ node.name }}</div>
                      <div v-if="node.project_code" class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">{{ node.project_code }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-2.5 whitespace-nowrap text-[var(--ink-secondary)]">
                  {{ driverLabel(node.driver_type) }}
                </td>
                <td class="px-4 py-2.5 whitespace-nowrap">
                  <StatusBadge
                    :variant="statusVariant(node.status)"
                    :label="statusText(node.status)"
                    :live="node.status === 'connected' || node.status === 'running'"
                  />
                </td>
                <td class="px-4 py-2.5 font-mono-code text-[var(--ink-secondary)] whitespace-nowrap">
                  {{ node.internal_proxy_addr || '等待上报' }}
                </td>
                <td class="px-4 py-2.5 text-right font-mono-code text-[var(--ink-secondary)] whitespace-nowrap">
                  {{ nodeTrafficMap.get(node.id) ? formatBytes(nodeTrafficMap.get(node.id) || 0) : '—' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="panel flex flex-col">
        <div class="px-5 py-3.5 border-b border-[var(--border-subtle)] flex items-center justify-between gap-2">
          <h2 class="text-[13.5px] font-semibold text-[var(--ink-primary)]">最新审计事件</h2>
          <button
            @click="emit('navigate', 'audits')"
            class="text-xs text-[var(--intent-primary-text)] hover:underline cursor-pointer"
          >
            查看全部 →
          </button>
        </div>
        <div class="p-4 flex-1">
          <div v-if="recentAudits.length === 0" class="py-10 text-center text-xs text-[var(--ink-subtle)]">
            暂无审计事件
          </div>
          <ol v-else class="relative border-l border-[var(--border-subtle)] ml-2 space-y-4">
            <li v-for="log in recentAudits" :key="log.id" class="pl-4 relative">
              <span
                :class="auditEventDotColor(log.event_type)"
                class="w-2 h-2 rounded-full absolute -left-[4.5px] top-1.5 ring-4 ring-[var(--surface-panel)]"
              ></span>
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <div class="text-xs text-[var(--ink-primary)] leading-snug">
                    <span class="font-semibold">{{ log.username || 'system' }}</span>
                    <span class="text-[var(--ink-muted)]"> · {{ auditSummary(log) }}</span>
                  </div>
                  <div v-if="log.target_addr" class="font-mono-code text-[10.5px] text-[var(--ink-subtle)] truncate mt-0.5">
                    {{ log.target_addr }}
                  </div>
                </div>
                <span class="font-mono-code text-[10.5px] text-[var(--ink-subtle)] whitespace-nowrap shrink-0">
                  {{ timeAgo(log.created_at) }}
                </span>
              </div>
            </li>
          </ol>
        </div>
      </div>
    </div>
  </section>
</template>
