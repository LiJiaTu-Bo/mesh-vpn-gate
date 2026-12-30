<script setup lang="ts">
import BaseModal from '../BaseModal.vue'
import StatusBadge from '../StatusBadge.vue'
import type { VPNNode } from '../../types'
import { driverLabel, parseRules } from '../../utils/format'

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
    max-width="max-w-md"
    @close="emit('close')"
  >
    <template v-if="node">
      <div class="flex items-center justify-between text-xs">
        <span class="text-[var(--ink-muted)]">当前状态</span>
        <StatusBadge
          :variant="node.status === 'connected' ? 'success' : 'neutral'"
          :label="node.status === 'connected' ? '在线可连接' : node.status"
          :live="node.status === 'connected'"
        />
      </div>

      <div class="space-y-1.5 text-xs">
        <div class="text-[var(--ink-muted)]">接管路由规则</div>
        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="r in parseRules(node.route_rules_json)"
            :key="r"
            class="px-2 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[11px] text-[var(--ink-secondary)] whitespace-nowrap"
          >
            {{ r }}
          </span>
          <span v-if="parseRules(node.route_rules_json).length === 0" class="text-[var(--ink-subtle)]">
            未配置规则
          </span>
        </div>
      </div>
    </template>

    <template #footer v-if="node">
      <div></div>
      <div class="flex items-center gap-2">
        <button @click="emit('close')" class="btn-ghost px-3 py-1.5 text-xs cursor-pointer">关闭</button>
        <button @click="emit('export', node.id)" class="btn-primary px-3.5 py-1.5 text-xs font-medium cursor-pointer">
          导出 Clash 配置
        </button>
      </div>
    </template>
  </BaseModal>
</template>
