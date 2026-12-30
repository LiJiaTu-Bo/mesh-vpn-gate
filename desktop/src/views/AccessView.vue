<script setup lang="ts">
import { computed, ref } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { AccessMethod, StatusFilter, TunnelMode, VPNNode } from '../types'
import { driverLabel, parseRules } from '../utils/format'

const props = defineProps<{
  vpns: VPNNode[]
  selectedNodeIds: number[]
  accessMethod: AccessMethod
  tunnelMode: TunnelMode
  localPort: number
  connected: boolean
  busy: boolean
}>()

const emit = defineEmits<{
  'update:accessMethod': [method: AccessMethod]
  'update:tunnelMode': [mode: TunnelMode]
  'toggle-node': [node: VPNNode]
  'select-all-online': []
  'clear-selection': []
  'toggle-connect': []
  'open-clash-export': [nodeId?: number]
  'import-clash': [nodeId?: number]
  'select-detail': [node: VPNNode]
  'open-guide': []
  notify: [msg: string]
}>()

const search = ref('')
const statusFilter = ref<StatusFilter>('all')
const copiedShell = ref(false)

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return props.vpns.filter((n) => {
    const okStatus = statusFilter.value === 'all' || n.status === statusFilter.value
    const okQuery =
      !q ||
      n.name.toLowerCase().includes(q) ||
      (n.project_code || '').toLowerCase().includes(q) ||
      n.driver_type.toLowerCase().includes(q)
    return okStatus && okQuery
  })
})

function copyShellProxy() {
  const cmd = `export http_proxy=http://127.0.0.1:${props.localPort} https_proxy=http://127.0.0.1:${props.localPort}`
  navigator.clipboard?.writeText(cmd)
  copiedShell.value = true
  emit('notify', '已复制终端代理环境变量')
  setTimeout(() => (copiedShell.value = false), 2000)
}
</script>

<template>
  <section class="space-y-4">
    <div class="flex items-center justify-between">
      <h2 class="text-sm font-semibold text-[var(--ink-primary)]">网络接入</h2>
      <button @click="emit('open-guide')" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">接入引导</button>
    </div>

    <div class="panel divide-y divide-[var(--border-subtle)]">
      <div class="px-4 py-3 flex flex-wrap items-center gap-3">
        <span class="text-xs text-[var(--ink-muted)] shrink-0">接入方式</span>
        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button
            @click="emit('update:accessMethod', 'clash')"
            :class="accessMethod === 'clash' ? 'seg-item-active' : 'seg-item'"
            class="px-3 py-1 whitespace-nowrap cursor-pointer"
          >
            外部 Clash（推荐共存）
          </button>
          <button
            @click="emit('update:accessMethod', 'builtin')"
            :class="accessMethod === 'builtin' ? 'seg-item-active' : 'seg-item'"
            class="px-3 py-1 whitespace-nowrap cursor-pointer"
          >
            内置 sing-box
          </button>
        </div>
      </div>

      <div v-if="accessMethod === 'clash'" class="px-4 py-3.5 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="text-xs font-medium text-[var(--ink-primary)]">Clash Verge Rev / ClashX 共存</div>
          <div class="text-[11px] text-[var(--ink-muted)] mt-0.5">一键导入订阅或写入全局扩展脚本，不影响原有机场配置</div>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <button @click="emit('open-clash-export')" :disabled="busy" class="btn-ghost px-3 py-1.5 text-xs cursor-pointer disabled:opacity-50">
            配置与脚本
          </button>
          <button @click="emit('import-clash')" :disabled="busy" class="btn-primary px-3.5 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50">
            一键导入 Clash
          </button>
        </div>
      </div>

      <div v-else class="px-4 py-3.5 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3 flex-wrap">
          <div class="seg-track flex items-center gap-0.5 text-xs">
            <button
              @click="emit('update:tunnelMode', 'proxy')"
              :disabled="connected"
              :class="tunnelMode === 'proxy' ? 'seg-item-active' : 'seg-item'"
              class="px-2.5 py-1 cursor-pointer disabled:opacity-60"
            >
              系统代理
            </button>
            <button
              @click="emit('update:tunnelMode', 'tun')"
              :disabled="connected"
              :class="tunnelMode === 'tun' ? 'seg-item-active' : 'seg-item'"
              class="px-2.5 py-1 cursor-pointer disabled:opacity-60"
            >
              TUN 网卡
            </button>
          </div>
          <span class="font-mono-code text-[11px] text-[var(--ink-muted)]">
            {{ connected ? `127.0.0.1:${localPort} 运行中` : '未启动本地接管' }}
          </span>
        </div>

        <div class="flex items-center gap-2">
          <button v-if="connected" @click="copyShellProxy" class="btn-ghost px-2.5 py-1.5 text-xs cursor-pointer">
            {{ copiedShell ? '已复制' : '复制终端代理' }}
          </button>
          <button
            @click="emit('toggle-connect')"
            :disabled="busy"
            :class="connected ? 'btn-danger' : 'btn-accent'"
            class="px-3.5 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
          >
            {{ busy ? '处理中...' : connected ? '断开连接' : `连接已选 (${selectedNodeIds.length})` }}
          </button>
        </div>
      </div>
    </div>

    <div class="space-y-2.5 pt-1">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5 flex-wrap">
          <span class="text-xs font-semibold text-[var(--ink-primary)]">环境列表</span>
          <span class="text-[11px] font-mono-code text-[var(--ink-subtle)]">
            显示 {{ filtered.length }} / 共 {{ vpns.length }} · 已选 {{ selectedNodeIds.length }}
          </span>
          <button @click="emit('select-all-online')" :disabled="connected" class="btn-ghost px-2 py-0.5 text-[11px] cursor-pointer disabled:opacity-50">
            全选在线
          </button>
          <button @click="emit('clear-selection')" :disabled="connected" class="btn-ghost px-2 py-0.5 text-[11px] cursor-pointer disabled:opacity-50">
            清空
          </button>
        </div>

        <div class="flex items-center gap-2">
          <input
            v-model="search"
            type="search"
            placeholder="搜索环境..."
            class="field-control px-2.5 py-1 text-xs w-40"
          />
          <select v-model="statusFilter" aria-label="筛选状态" class="field-control px-2 py-1 text-xs cursor-pointer">
            <option value="all">全部</option>
            <option value="connected">在线</option>
            <option value="stopped">已停止</option>
          </select>
        </div>
      </div>

      <div class="panel overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-[var(--surface-subtle)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
            <tr>
              <th class="px-4 py-2.5">环境</th>
              <th class="px-4 py-2.5">规则</th>
              <th class="px-4 py-2.5">状态</th>
              <th class="px-4 py-2.5 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
            <tr v-if="filtered.length === 0">
              <td colspan="4" class="px-4 py-10 text-center text-[var(--ink-muted)]">暂无匹配的 VPN 环境</td>
            </tr>
            <tr v-for="node in filtered" :key="node.id" class="hover:bg-[var(--surface-hover)] transition-colors">
              <td class="px-4 py-2.5">
                <div class="flex items-center gap-2.5">
                  <input
                    type="checkbox"
                    :checked="selectedNodeIds.includes(node.id)"
                    :disabled="connected || node.status !== 'connected'"
                    @change="emit('toggle-node', node)"
                    class="w-3.5 h-3.5 accent-emerald-600 cursor-pointer shrink-0"
                  />
                  <ProtocolIcon :driver="node.driver_type" />
                  <div class="min-w-0">
                    <div class="font-medium text-xs text-[var(--ink-primary)] truncate">{{ node.name }}</div>
                    <div class="text-[11px] text-[var(--ink-subtle)]">{{ driverLabel(node.driver_type) }}</div>
                  </div>
                </div>
              </td>
              <td class="px-4 py-2.5 font-mono-code text-[var(--ink-secondary)] whitespace-nowrap">
                {{ parseRules(node.route_rules_json).length }} 条
              </td>
              <td class="px-4 py-2.5 whitespace-nowrap">
                <StatusBadge
                  :variant="node.status === 'connected' ? 'success' : 'neutral'"
                  :label="node.status === 'connected' ? '在线' : '已停止'"
                  :live="node.status === 'connected'"
                />
              </td>
              <td class="px-4 py-2.5 text-right whitespace-nowrap space-x-2">
                <button
                  v-if="node.status === 'connected'"
                  @click="emit('import-clash', node.id)"
                  class="text-[11px] font-medium text-[var(--intent-primary-text)] hover:underline cursor-pointer"
                >
                  导入 Clash
                </button>
                <button
                  @click="emit('select-detail', node)"
                  class="text-[11px] font-medium text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
                >
                  详情
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>
