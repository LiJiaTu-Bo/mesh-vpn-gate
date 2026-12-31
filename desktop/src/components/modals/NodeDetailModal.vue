<script setup lang="ts">
import BaseModal from '../BaseModal.vue'
import ProtocolIcon from '../ProtocolIcon.vue'
import StatusBadge from '../StatusBadge.vue'
import type { VPNNode } from '../../types'
import { driverLabel, parseRulesGrouped } from '../../utils/format'

defineProps<{ node: VPNNode | null }>()

const emit = defineEmits<{
  close: []
  export: [nodeId: number]
}>()
</script>

<template>
  <BaseModal
    :open="Boolean(node)"
    :title="node ? node.name : '节点详情'"
    :subtitle="node ? driverLabel(node.driver_type) : ''"
    max-width="max-w-lg"
    @close="emit('close')"
  >
    <template v-if="node">
      <div class="space-y-4">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-2.5">
            <ProtocolIcon :driver="node.driver_type" />
            <span class="text-xs text-[var(--ink-muted)]">当前状态</span>
          </div>
          <StatusBadge
            :variant="node.status === 'connected' ? 'success' : 'neutral'"
            :label="node.status === 'connected' ? '在线可连接' : '已停止'"
            :live="node.status === 'connected'"
          />
        </div>

        <!-- 2 列信息网格 -->
        <div class="grid grid-cols-2 gap-2.5 text-xs">
          <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] space-y-1">
            <div class="text-[11px] text-[var(--ink-subtle)]">项目代号</div>
            <div class="font-mono-code font-semibold text-[var(--ink-primary)]">{{ node.project_code || '—' }}</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] space-y-1">
            <div class="text-[11px] text-[var(--ink-subtle)]">运行模式</div>
            <div class="font-semibold text-[var(--ink-primary)]">
              {{ node.runtime_mode === 'external' ? '外置 Agent' : 'Docker 容器' }}
            </div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] space-y-1">
            <div class="text-[11px] text-[var(--ink-subtle)]">接管网段 (CIDR)</div>
            <div class="font-mono-code font-semibold text-[var(--ink-primary)]">
              {{ parseRulesGrouped(node.route_rules_json).cidrs.length }} 条
            </div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] space-y-1">
            <div class="text-[11px] text-[var(--ink-subtle)]">接管域名</div>
            <div class="font-mono-code font-semibold text-[var(--ink-primary)]">
              {{ parseRulesGrouped(node.route_rules_json).domains.length }} 个
            </div>
          </div>
        </div>

        <div class="space-y-2 text-xs">
          <div class="text-[var(--ink-muted)] font-medium">接管路由规则</div>
          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="r in parseRulesGrouped(node.route_rules_json).cidrs"
              :key="`c-${r}`"
              class="rule-chip rule-chip-cidr px-2 py-0.5"
            >
              {{ r }}
            </span>
            <span
              v-for="r in parseRulesGrouped(node.route_rules_json).domains"
              :key="`d-${r}`"
              class="rule-chip rule-chip-domain px-2 py-0.5"
            >
              {{ r }}
            </span>
            <span
              v-if="parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length === 0"
              class="text-[var(--ink-subtle)]"
            >
              未配置规则
            </span>
          </div>
        </div>

        <div class="px-3 py-2.5 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[11.5px] text-[var(--intent-primary-text)]">
          该节点流量经统一网关鉴权后转发，未命中规则的流量默认直连。
        </div>
      </div>
    </template>

    <template #footer v-if="node">
      <button @click="emit('close')" class="btn-ghost px-3.5 py-1.5 text-xs cursor-pointer">关闭</button>
      <button @click="emit('export', node.id)" class="btn-brand px-4 py-1.5 text-xs font-semibold cursor-pointer">
        导出 Clash 配置
      </button>
    </template>
  </BaseModal>
</template>
