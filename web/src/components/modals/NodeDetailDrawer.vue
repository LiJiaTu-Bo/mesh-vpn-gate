<script setup lang="ts">
import { ref, watch } from 'vue'
import SlideDrawer from '../SlideDrawer.vue'
import ProtocolIcon from '../ProtocolIcon.vue'
import StatusBadge from '../StatusBadge.vue'
import type { VPNNode } from '../../types'
import { driverLabel, parseRulesList, statusText, statusVariant } from '../../utils/format'

const props = defineProps<{
  node: VPNNode | null
  fetchLogs: (nodeId: number) => Promise<string>
}>()

const emit = defineEmits<{
  close: []
  toggle: [node: VPNNode]
  remove: [node: VPNNode]
  copy: [text: string, label: string]
}>()

const logs = ref('')
const logsLoading = ref(false)

async function loadLogs() {
  if (!props.node || props.node.runtime_mode !== 'docker') {
    logs.value = ''
    return
  }
  logsLoading.value = true
  try {
    logs.value = await props.fetchLogs(props.node.id)
  } catch (err: any) {
    logs.value = `读取失败: ${err.message || '未知错误'}`
  } finally {
    logsLoading.value = false
  }
}

watch(
  () => props.node?.id,
  () => {
    loadLogs()
  },
  { immediate: true }
)
</script>

<template>
  <SlideDrawer
    :open="Boolean(node)"
    :title="node ? node.name : '节点详情'"
    :subtitle="node ? `${driverLabel(node.driver_type)} · ${node.runtime_mode === 'docker' ? 'Docker 隔离容器' : '外置 VM Agent'}` : ''"
    @close="emit('close')"
  >
    <template v-if="node">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-3 min-w-0">
          <ProtocolIcon :driver="node.driver_type" />
          <div class="min-w-0">
            <div class="font-mono-code text-xs text-[var(--ink-muted)] truncate">
              {{ node.project_code || `node-${node.id}` }}
            </div>
            <div class="text-[11px] text-[var(--ink-subtle)] truncate">{{ node.description || '无备注说明' }}</div>
          </div>
        </div>
        <StatusBadge :variant="statusVariant(node.status)" :label="statusText(node.status)" />
      </div>

      <div
        v-if="node.last_error"
        class="p-3 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-xs text-[var(--intent-danger-text)] break-all"
      >
        {{ node.last_error }}
      </div>

      <div class="space-y-2.5 text-xs border-t border-[var(--border-subtle)] pt-4">
        <div class="flex items-center justify-between gap-3">
          <span class="text-[var(--ink-muted)]">内部 SOCKS5 出口</span>
          <button
            v-if="node.internal_proxy_addr"
            @click="emit('copy', node.internal_proxy_addr, '已复制内部出口地址')"
            class="font-mono-code text-[var(--ink-primary)] hover:text-[var(--intent-primary-text)] cursor-pointer"
          >
            {{ node.internal_proxy_addr }}
          </button>
          <span v-else class="text-[var(--ink-subtle)]">等待上报</span>
        </div>
        <div v-if="node.container_id" class="flex items-center justify-between gap-3">
          <span class="text-[var(--ink-muted)]">容器 ID</span>
          <span class="font-mono-code text-[var(--ink-secondary)]">{{ node.container_id.slice(0, 12) }}</span>
        </div>
      </div>

      <div class="space-y-2 border-t border-[var(--border-subtle)] pt-4">
        <div class="text-xs font-medium text-[var(--ink-muted)]">
          接管路由规则（{{ parseRulesList(node.route_rules_json).length }}）
        </div>
        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="rule in parseRulesList(node.route_rules_json)"
            :key="rule"
            class="px-2 py-1 rounded-md bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[11px] text-[var(--ink-secondary)]"
          >
            {{ rule }}
          </span>
          <span v-if="parseRulesList(node.route_rules_json).length === 0" class="text-xs text-[var(--ink-subtle)]">
            未配置规则
          </span>
        </div>
      </div>

      <div v-if="node.runtime_mode === 'docker'" class="space-y-2.5 border-t border-[var(--border-subtle)] pt-4">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium text-[var(--ink-muted)]">容器运行日志</span>
          <div class="flex items-center gap-1.5">
            <button @click="loadLogs" :disabled="logsLoading" class="btn-ghost px-2.5 py-1 text-[11px] cursor-pointer disabled:opacity-50">
              {{ logsLoading ? '读取中...' : '刷新日志' }}
            </button>
            <button @click="emit('copy', logs, '已复制容器日志')" :disabled="!logs" class="btn-ghost px-2.5 py-1 text-[11px] cursor-pointer disabled:opacity-50">
              复制日志
            </button>
          </div>
        </div>
        <pre class="p-3.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[11px] leading-relaxed text-[var(--ink-secondary)] max-h-[340px] overflow-auto whitespace-pre-wrap">{{ logsLoading ? '正在拉取日志...' : (logs || '(暂无日志输出)') }}</pre>
      </div>
    </template>

    <template #footer v-if="node">
      <button @click="emit('remove', node)" class="btn-danger px-3 py-1.5 text-xs cursor-pointer">删除节点</button>
      <div class="flex items-center gap-2">
        <button @click="emit('close')" class="btn-ghost px-3 py-1.5 text-xs cursor-pointer">关闭</button>
        <button
          @click="emit('toggle', node)"
          :class="node.status === 'connected' ? 'btn-ghost' : 'btn-primary'"
          class="px-3.5 py-1.5 text-xs font-medium cursor-pointer"
        >
          {{ node.status === 'connected' ? '停止容器' : '启动容器' }}
        </button>
      </div>
    </template>
  </SlideDrawer>
</template>
