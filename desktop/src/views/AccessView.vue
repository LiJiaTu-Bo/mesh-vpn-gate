<script setup lang="ts">
import { computed, ref } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { AccessMethod, StatusFilter, TunnelMode, VPNNode } from '../types'
import { driverLabel, parseRulesGrouped } from '../utils/format'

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
  <section class="space-y-4 pb-16">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h2 class="text-sm font-semibold text-[var(--ink-primary)]">网络接入与节点分流</h2>
        <p class="text-[11.5px] text-[var(--ink-muted)] mt-0.5">推荐使用外部 Clash 全局扩展脚本与原有机场无侵入共存</p>
      </div>
      <button @click="emit('open-guide')" class="btn-ghost h-[32px] px-3 text-xs cursor-pointer">接入引导</button>
    </div>

    <div class="panel divide-y divide-[var(--border-subtle)]">
      <div class="px-4 py-3 flex flex-wrap items-center gap-3">
        <span class="text-xs text-[var(--ink-muted)] shrink-0">接入方式</span>
        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button
            @click="emit('update:accessMethod', 'clash')"
            :class="accessMethod === 'clash' ? 'seg-item-active !bg-[var(--intent-primary)] !text-white !border-transparent' : 'seg-item'"
            class="px-3 py-1 whitespace-nowrap cursor-pointer"
          >
            外部 Clash（推荐共存）
          </button>
          <button
            @click="emit('update:accessMethod', 'builtin')"
            :class="accessMethod === 'builtin' ? 'seg-item-active !bg-[var(--intent-primary)] !text-white !border-transparent' : 'seg-item'"
            class="px-3 py-1 whitespace-nowrap cursor-pointer"
          >
            内置 sing-box
          </button>
        </div>
      </div>

      <div v-if="accessMethod === 'clash'" class="p-4 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span class="text-[13px] font-semibold text-[var(--ink-primary)]">Clash Verge 全局扩展脚本</span>
              <span class="px-1.5 py-0.5 rounded bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[10px] font-mono-code font-semibold text-[var(--intent-success-text)]">
                Ready
              </span>
            </div>
            <div class="text-[11.5px] text-[var(--ink-muted)]">一键导入订阅或写入扩展脚本，无侵入叠加项目节点与分流规则</div>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <button @click="emit('open-clash-export')" :disabled="busy" class="btn-ghost h-[32px] px-3 text-xs cursor-pointer disabled:opacity-50">
              配置与脚本
            </button>
            <button @click="emit('import-clash')" :disabled="busy" class="btn-brand h-[32px] px-3.5 text-xs font-semibold cursor-pointer disabled:opacity-50">
              一键导入 Clash
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-3 pt-1">
          <div class="p-3 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] flex items-center justify-between gap-3">
            <div class="min-w-0">
              <div class="text-xs font-semibold text-[var(--ink-primary)]">sing-box JSON 配置</div>
              <div class="text-[11px] text-[var(--ink-subtle)] truncate">动态生成分流规则与本地 mixed 入站</div>
            </div>
            <button @click="emit('update:accessMethod', 'builtin')" class="btn-ghost px-2.5 py-1 text-[11px] shrink-0 cursor-pointer">
              切换内置
            </button>
          </div>

          <div class="terminal-box px-3 py-2 flex items-center justify-between gap-2.5">
            <code class="font-mono-code text-[11px] truncate select-all">
              export http_proxy=http://127.0.0.1:{{ localPort }} https_proxy=http://127.0.0.1:{{ localPort }}
            </code>
            <button
              @click="copyShellProxy"
              class="px-2 py-0.5 rounded bg-white/10 hover:bg-white/20 text-[11px] font-medium text-white shrink-0 cursor-pointer transition-colors"
            >
              {{ copiedShell ? '已复制' : '复制' }}
            </button>
          </div>
        </div>
      </div>

      <div v-else class="px-4 py-3.5 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 flex-wrap">
            <span class="inline-flex items-center gap-2">
              <span :class="connected ? 'status-dot-live' : 'bg-[var(--ink-subtle)]'" class="w-2 h-2 rounded-full shrink-0"></span>
              <span class="font-mono-code text-xs font-medium text-[var(--ink-primary)]">
                {{ connected ? `127.0.0.1:${localPort}` : '未启动本地接管' }}
              </span>
            </span>

            <div class="seg-track flex items-center gap-0.5 text-xs">
              <button
                @click="emit('update:tunnelMode', 'proxy')"
                :disabled="connected"
                :class="tunnelMode === 'proxy' ? 'seg-item-active' : 'seg-item'"
                class="px-2.5 py-1 cursor-pointer disabled:opacity-60"
              >
                Proxy 系统代理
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
          </div>

          <button
            @click="emit('toggle-connect')"
            :disabled="busy"
            :class="connected ? 'btn-danger' : 'btn-accent'"
            class="h-[32px] px-3.5 text-xs font-semibold cursor-pointer disabled:opacity-50"
          >
            {{ busy ? '处理中...' : connected ? '断开连接' : `连接已选 (${selectedNodeIds.length})` }}
          </button>
        </div>

        <div v-if="connected" class="terminal-box px-3 py-2 flex items-center justify-between gap-3">
          <code class="font-mono-code text-[11px] truncate select-all">
            export http_proxy=http://127.0.0.1:{{ localPort }} https_proxy=http://127.0.0.1:{{ localPort }}
          </code>
          <button
            @click="copyShellProxy"
            class="px-2 py-0.5 rounded bg-white/10 hover:bg-white/20 text-[11px] font-medium text-white shrink-0 cursor-pointer transition-colors"
          >
            {{ copiedShell ? '已复制' : '复制' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 节点选择列表面板 -->
    <div class="space-y-2.5 pt-1">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5 flex-wrap">
          <span class="text-xs font-semibold text-[var(--ink-primary)]">节点列表</span>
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
            placeholder="搜索节点或代号…"
            class="field-control px-2.5 py-1 text-xs w-44"
          />
          <div class="seg-track flex items-center gap-0.5 text-[11px]">
            <button @click="statusFilter = 'all'" :class="statusFilter === 'all' ? 'seg-item-active' : 'seg-item'" class="px-2 py-0.5 cursor-pointer">全部</button>
            <button @click="statusFilter = 'connected'" :class="statusFilter === 'connected' ? 'seg-item-active' : 'seg-item'" class="px-2 py-0.5 cursor-pointer">在线</button>
            <button @click="statusFilter = 'stopped'" :class="statusFilter === 'stopped' ? 'seg-item-active' : 'seg-item'" class="px-2 py-0.5 cursor-pointer">已停止</button>
          </div>
        </div>
      </div>

      <div class="panel overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
            <tr>
              <th class="px-4 py-2.5">节点</th>
              <th class="px-4 py-2.5">分流规则</th>
              <th class="px-4 py-2.5">状态</th>
              <th class="px-4 py-2.5 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
            <tr v-if="filtered.length === 0">
              <td colspan="4" class="px-4 py-10 text-center text-[var(--ink-muted)]">暂无匹配的 VPN 节点</td>
            </tr>
            <tr
              v-for="node in filtered"
              :key="node.id"
              class="hover:bg-[var(--surface-hover)] transition-colors"
            >
              <td class="px-4 py-2.5">
                <div class="flex items-center gap-2.5">
                  <input
                    type="checkbox"
                    :checked="selectedNodeIds.includes(node.id)"
                    :disabled="connected || node.status !== 'connected'"
                    @change="emit('toggle-node', node)"
                    class="w-4 h-4 rounded accent-[var(--intent-primary)] cursor-pointer shrink-0 disabled:opacity-40 disabled:cursor-not-allowed"
                  />
                  <ProtocolIcon :driver="node.driver_type" />
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5">
                      <span class="font-semibold text-xs text-[var(--ink-primary)] truncate">{{ node.name }}</span>
                      <span v-if="node.project_code" class="font-mono-code text-[10px] text-[var(--ink-subtle)]">{{ node.project_code }}</span>
                    </div>
                    <div class="flex items-center gap-1.5 mt-0.5">
                      <span class="text-[11px] text-[var(--ink-subtle)]">{{ driverLabel(node.driver_type) }}</span>
                      <span v-if="node.runtime_mode === 'external'" class="badge-agent">外置</span>
                    </div>
                  </div>
                </div>
              </td>
              <td class="px-4 py-2.5">
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="c in parseRulesGrouped(node.route_rules_json).cidrs.slice(0, 1)"
                    :key="`c-${c}`"
                    class="rule-chip rule-chip-cidr"
                  >
                    {{ c }}
                  </span>
                  <span
                    v-for="d in parseRulesGrouped(node.route_rules_json).domains.slice(0, 1)"
                    :key="`d-${d}`"
                    class="rule-chip rule-chip-domain"
                  >
                    {{ d }}
                  </span>
                  <span
                    v-if="parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length > 2"
                    class="text-[10.5px] font-mono-code text-[var(--ink-subtle)] self-center"
                  >
                    +{{ parseRulesGrouped(node.route_rules_json).cidrs.length + parseRulesGrouped(node.route_rules_json).domains.length - 2 }}
                  </span>
                </div>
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

    <!-- 底部固定连接操作栏 -->
    <div class="sticky bottom-0 -mx-5 -mb-5 px-5 py-3 bg-[var(--surface-panel)]/95 backdrop-blur border-t border-[var(--border-default)] flex flex-wrap items-center justify-between gap-3">
      <div class="text-xs font-mono-code text-[var(--ink-muted)]">
        已选 <strong class="text-[var(--ink-primary)]">{{ selectedNodeIds.length }}</strong> 个节点 · 本地端口
        <strong class="text-[var(--ink-primary)]">127.0.0.1:{{ localPort }}</strong>
      </div>

      <div class="flex items-center gap-2.5">
        <div class="seg-track flex items-center gap-0.5 text-[11px]">
          <button
            @click="emit('update:tunnelMode', 'proxy')"
            :disabled="connected"
            :class="tunnelMode === 'proxy' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 cursor-pointer disabled:opacity-60"
          >
            Proxy
          </button>
          <button
            @click="emit('update:tunnelMode', 'tun')"
            :disabled="connected"
            :class="tunnelMode === 'tun' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 cursor-pointer disabled:opacity-60"
          >
            TUN
          </button>
        </div>

        <button
          @click="emit('toggle-connect')"
          :disabled="busy || (!connected && selectedNodeIds.length === 0)"
          :class="connected ? 'btn-danger' : 'btn-brand'"
          class="h-[34px] px-4 text-xs font-semibold cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '处理中…' : connected ? '断开连接' : '启动连接' }}
        </button>
      </div>
    </div>
  </section>
</template>
