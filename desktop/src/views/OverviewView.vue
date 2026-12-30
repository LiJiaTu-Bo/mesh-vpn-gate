<script setup lang="ts">
import { ref } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { OverviewLayout, VPNNode } from '../types'
import { driverLabel, parseRules } from '../utils/format'

defineProps<{ vpns: VPNNode[] }>()

const emit = defineEmits<{ select: [node: VPNNode] }>()

const layout = ref<OverviewLayout>('grid')
</script>

<template>
  <section class="dot-canvas p-5 min-h-[420px] flex flex-col gap-4">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h2 class="text-sm font-semibold text-[var(--ink-primary)]">已授权环境</h2>
        <p class="text-[11px] text-[var(--ink-muted)] mt-0.5">点击任意节点查看规则并导出 Clash 配置</p>
      </div>
      <div class="seg-track flex items-center gap-0.5 text-xs">
        <button
          @click="layout = 'grid'"
          :class="layout === 'grid' ? 'seg-item-active' : 'seg-item'"
          class="px-2.5 py-1 cursor-pointer"
        >
          卡片
        </button>
        <button
          @click="layout = 'list'"
          :class="layout === 'list' ? 'seg-item-active' : 'seg-item'"
          class="px-2.5 py-1 cursor-pointer"
        >
          列表
        </button>
      </div>
    </div>

    <div v-if="vpns.length === 0" class="flex-1 flex items-center justify-center text-xs text-[var(--ink-muted)]">
      暂未分配任何 VPN 环境，请联系管理员授权
    </div>

    <div
      v-else
      :class="layout === 'grid' ? 'grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3' : 'space-y-2'"
    >
      <div
        v-for="node in vpns"
        :key="node.id"
        @click="emit('select', node)"
        class="subcard p-3.5 space-y-2.5 cursor-pointer"
      >
        <div class="flex items-start justify-between gap-2.5">
          <div class="flex items-center gap-2.5 min-w-0">
            <ProtocolIcon :driver="node.driver_type" />
            <div class="min-w-0">
              <div class="font-semibold text-xs text-[var(--ink-primary)] truncate">{{ node.name }}</div>
              <div class="text-[11px] text-[var(--ink-subtle)] truncate">{{ driverLabel(node.driver_type) }}</div>
            </div>
          </div>
          <StatusBadge
            :variant="node.status === 'connected' ? 'success' : 'neutral'"
            :label="node.status === 'connected' ? '运行中' : '已停止'"
            :live="node.status === 'connected'"
          />
        </div>

        <div class="flex items-center justify-between gap-2 pt-2 border-t border-[var(--border-subtle)]">
          <div class="flex items-center gap-1 min-w-0 overflow-hidden">
            <span
              v-for="r in parseRules(node.route_rules_json).slice(0, 2)"
              :key="r"
              class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[10px] text-[var(--ink-secondary)] truncate max-w-[110px]"
            >
              {{ r }}
            </span>
            <span v-if="parseRules(node.route_rules_json).length === 0" class="text-[10px] text-[var(--ink-subtle)]">
              未配置规则
            </span>
          </div>
          <span class="font-mono-code text-[10px] text-[var(--ink-subtle)] shrink-0 whitespace-nowrap">
            {{ parseRules(node.route_rules_json).length }} 规则
          </span>
        </div>
      </div>
    </div>
  </section>
</template>
