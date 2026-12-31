<script setup lang="ts">
import { ref, watch } from 'vue'
import SlideDrawer from '../SlideDrawer.vue'
import ProtocolIcon from '../ProtocolIcon.vue'
import StatusBadge from '../StatusBadge.vue'
import type { VPNNode } from '../../types'
import { driverLabel, parseRulesGrouped, statusText, statusVariant, timeAgo } from '../../utils/format'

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
        <StatusBadge
          :variant="statusVariant(node.status)"
          :label="statusText(node.status)"
          :live="node.status === 'connected' || node.status === 'running'"
        />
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
        <div v-if="node.last_heartbeat_at" class="flex items-center justify-between gap-3">
          <span class="text-[var(--ink-muted)]">最近心跳</span>
          <span class="font-mono-code text-[var(--ink-secondary)]">{{ timeAgo(node.last_heartbeat_at) }}</span>
        </div>
        <div v-if="node.container_id" class="flex items-center justify-between gap-3">
          <span class="text-[var(--ink-muted)]">容器 ID</span>
          <button
            @click="emit('copy', node.container_id, '已复制容器 ID')"
            class="font-mono-code text-[var(--ink-secondary)] hover:text-[var(--intent-primary-text)] cursor-pointer"
          >
            {{ node.container_id.slice(0, 12) }}
          </button>
        </div>
      </div>

      <div class="space-y-2.5 border-t border-[var(--border-subtle)] pt-4">
        <div class="text-xs font-medium text-[var(--ink-muted)]">
          接管路由规则（{{ parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length }}）
        </div>
        <div v-if="parseRulesGrouped(node.route_rules_json).cidrs.length > 0" class="space-y-1">
          <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">CIDR 网段</div>
          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="rule in parseRulesGrouped(node.route_rules_json).cidrs"
              :key="`c-${rule}`"
              class="rule-chip rule-chip-cidr px-2 py-1"
            >
              {{ rule }}
            </span>
          </div>
        </div>
        <div v-if="parseRulesGrouped(node.route_rules_json).domains.length > 0" class="space-y-1">
          <div class="text-[10.5px] font-mono-code text-[var(--ink-subtle)]">DOMAIN 域名后缀</div>
          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="rule in parseRulesGrouped(node.route_rules_json).domains"
              :key="`d-${rule}`"
              class="rule-chip rule-chip-domain px-2 py-1"
            >
              {{ rule }}
            </span>
          </div>
        </div>
        <span
          v-if="parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length === 0"
          class="text-xs text-[var(--ink-subtle)]"
        >
          未配置规则
        </span>
      </div>

      <div v-if="node.runtime_mode === 'external'" class="border-t border-[var(--border-subtle)] pt-4">
        <div class="p-3 rounded-lg bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-xs text-[var(--intent-warning-text)]">
          外置 Agent 节点不提供容器日志，请在虚拟机侧查看 vpn-agent 输出。
        </div>
      </div>

      <div v-if="node.runtime_mode === 'docker'" class="space-y-2 border-t border-[var(--border-subtle)] pt-4">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium text-[var(--ink-muted)]">容器实时日志</span>
          <div class="flex items-center gap-1.5">
            <button @click="loadLogs" :disabled="logsLoading" class="btn-ghost px-2.5 py-1 text-[11px] cursor-pointer disabled:opacity-50">
              {{ logsLoading ? '读取中...' : '刷新' }}
            </button>
            <button @click="emit('copy', logs, '已复制容器日志')" :disabled="!logs" class="btn-ghost px-2.5 py-1 text-[11px] cursor-pointer disabled:opacity-50">
              复制
            </button>
          </div>
        </div>
        <div class="terminal-box">
          <div class="terminal-bar px-3 py-1.5 flex items-center justify-between text-[10.5px] font-mono-code">
            <span class="inline-flex items-center gap-2">
              <span class="inline-flex items-center gap-1" aria-hidden="true">
                <span class="w-2.5 h-2.5 rounded-full bg-rose-500/80"></span>
                <span class="w-2.5 h-2.5 rounded-full bg-amber-400/80"></span>
                <span class="w-2.5 h-2.5 rounded-full bg-emerald-400/80"></span>
              </span>
              <span>docker logs vpn-node-{{ node.id }}</span>
            </span>
            <span>{{ node.project_code || `node-${node.id}` }}</span>
          </div>
          <pre class="p-3.5 font-mono-code text-[11px] leading-relaxed max-h-[340px] overflow-auto whitespace-pre-wrap">{{ logsLoading ? '正在拉取日志...' : (logs || '(暂无日志输出)') }}</pre>
        </div>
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
