<script setup lang="ts">
import { computed } from 'vue'
import type { VPNNode } from '../../types'
import { driverLabel } from '../../utils/format'

const props = defineProps<{
  vpns: VPNNode[]
}>()

const emit = defineEmits<{
  select: [node: VPNNode]
}>()

const displayedNodes = computed(() => props.vpns.slice(0, 6))
const extraCount = computed(() => Math.max(0, props.vpns.length - 6))

const positions = [
  { x: 66, y: 46 },
  { x: 294, y: 46 },
  { x: 54, y: 120 },
  { x: 306, y: 120 },
  { x: 66, y: 194 },
  { x: 294, y: 194 },
]

function pathTo(x: number, y: number): string {
  const cx = 180
  const cy = 120
  const midX = (cx + x) / 2
  return `M ${cx} ${cy} C ${midX} ${cy}, ${midX} ${y}, ${x} ${y}`
}

function isOnline(status: string): boolean {
  return status === 'connected' || status === 'running'
}
</script>

<template>
  <div class="panel p-4 sm:p-5 flex flex-col gap-3 h-full">
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-[13.5px] font-semibold text-[var(--ink-primary)]">VPN 网格拓扑</h2>
      <span class="font-mono-code text-[11px] text-[var(--ink-subtle)]">
        {{ vpns.filter((v) => isOnline(v.status)).length }} / {{ vpns.length }} 在线
      </span>
    </div>

    <div class="flex-1 flex items-center justify-center min-h-[220px]">
      <div v-if="vpns.length === 0" class="text-center space-y-1 text-xs text-[var(--ink-subtle)]">
        <div>尚未添加 VPN 节点</div>
        <div class="text-[11px]">添加后将在此呈现网关连接拓扑</div>
      </div>

      <svg v-else viewBox="0 0 360 240" class="w-full h-[220px]" role="img" aria-label="VPN 网格拓扑图">
        <defs>
          <linearGradient id="gw-node-grad" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stop-color="#3B82F6" />
            <stop offset="100%" stop-color="#0EA5E9" />
          </linearGradient>
        </defs>

        <!-- 连线 -->
        <g v-for="(node, idx) in displayedNodes" :key="`edge-${node.id}`">
          <path
            :d="pathTo(positions[idx].x, positions[idx].y)"
            fill="none"
            :stroke="isOnline(node.status) ? '#3B82F6' : 'var(--border-strong)'"
            :stroke-opacity="isOnline(node.status) ? 0.65 : 0.45"
            :stroke-width="isOnline(node.status) ? 1.8 : 1.2"
            :stroke-dasharray="isOnline(node.status) ? '4 4' : '3 4'"
            :class="isOnline(node.status) ? 'flow-dash' : ''"
          />
        </g>

        <!-- 外围节点卡 -->
        <g
          v-for="(node, idx) in displayedNodes"
          :key="node.id"
          class="cursor-pointer"
          @click="emit('select', node)"
        >
          <rect
            :x="positions[idx].x - 48"
            :y="positions[idx].y - 20"
            width="96"
            height="40"
            rx="8"
            fill="var(--surface-elevated)"
            :stroke="isOnline(node.status) ? 'var(--intent-success-border)' : 'var(--border-default)'"
            stroke-width="1.2"
          />
          <circle
            :cx="positions[idx].x - 36"
            :cy="positions[idx].y - 6"
            r="3.2"
            :fill="isOnline(node.status) ? 'var(--intent-success)' : 'var(--ink-subtle)'"
          />
          <text
            :x="positions[idx].x - 28"
            :y="positions[idx].y - 2.5"
            class="fill-[var(--ink-primary)] text-[10px] font-semibold"
          >
            {{ (node.project_code || node.name).slice(0, 9) }}
          </text>
          <text
            :x="positions[idx].x - 38"
            :y="positions[idx].y + 11"
            class="fill-[var(--ink-subtle)] text-[9px] font-mono-code"
          >
            {{ driverLabel(node.driver_type).slice(0, 12) }}
          </text>
        </g>

        <!-- 中心网关节点 -->
        <g>
          <circle cx="180" cy="120" r="34" fill="url(#gw-node-grad)" opacity="0.16" />
          <circle cx="180" cy="120" r="26" fill="url(#gw-node-grad)" />
          <text x="180" y="117" text-anchor="middle" fill="#ffffff" class="text-[10.5px] font-mono-code font-bold">
            GW
          </text>
          <text x="180" y="130" text-anchor="middle" fill="rgba(255,255,255,0.9)" class="text-[8.5px] font-mono-code">
            :10800
          </text>
        </g>
      </svg>
    </div>

    <div v-if="extraCount > 0" class="text-[11px] text-center font-mono-code text-[var(--ink-subtle)]">
      其余 {{ extraCount }} 个节点请在「VPN 节点」页查看
    </div>
  </div>
</template>
