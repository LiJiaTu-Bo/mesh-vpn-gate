<script setup lang="ts">
import { computed, ref } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { VPNNode, VpnStatusFilter } from '../types'
import { driverLabel, parseRulesList, statusText, statusVariant } from '../utils/format'

const props = defineProps<{ vpns: VPNNode[] }>()

const emit = defineEmits<{
  create: []
  select: [node: VPNNode]
  toggle: [node: VPNNode]
  copy: [text: string, label: string]
}>()

const search = ref('')
const statusFilter = ref<VpnStatusFilter>('all')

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
</script>

<template>
  <section class="space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1 min-w-[240px]">
        <input
          v-model="search"
          type="search"
          aria-label="搜索 VPN 节点"
          placeholder="搜索名称、代号或协议..."
          class="field-control w-full max-w-[240px] px-3 py-1.5 text-xs"
        />
        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button
            @click="statusFilter = 'all'"
            :class="statusFilter === 'all' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            全部
          </button>
          <button
            @click="statusFilter = 'connected'"
            :class="statusFilter === 'connected' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            已连接
          </button>
          <button
            @click="statusFilter = 'stopped'"
            :class="statusFilter === 'stopped' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            已停止
          </button>
        </div>
        <span class="text-xs text-[var(--ink-subtle)] font-mono-code">
          显示 {{ filtered.length }} / 共 {{ vpns.length }}
        </span>
      </div>

      <button @click="emit('create')" class="btn-primary px-3.5 py-1.5 text-xs font-medium whitespace-nowrap cursor-pointer">
        新增节点
      </button>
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
            <th class="px-4 py-2.5 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
          <tr v-if="filtered.length === 0">
            <td colspan="6" class="px-4 py-12 text-center text-[var(--ink-muted)]">
              暂无匹配的 VPN 节点，点击右上角「新增节点」添加
            </td>
          </tr>
          <tr
            v-for="node in filtered"
            :key="node.id"
            @click="emit('select', node)"
            class="row-hover cursor-pointer"
          >
            <td class="px-4 py-3">
              <div class="flex items-center gap-3 min-w-0">
                <ProtocolIcon :driver="node.driver_type" />
                <div class="min-w-0">
                  <div class="font-medium text-[13px] text-[var(--ink-primary)] truncate">{{ node.name }}</div>
                  <div v-if="node.project_code" class="font-mono-code text-[11px] text-[var(--ink-subtle)] truncate">
                    {{ node.project_code }}
                  </div>
                </div>
              </div>
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="text-[var(--ink-primary)]">{{ driverLabel(node.driver_type) }}</div>
              <div class="text-[11px] text-[var(--ink-subtle)]">
                {{ node.runtime_mode === 'docker' ? 'Docker 容器' : '外置 Agent' }}
              </div>
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <StatusBadge :variant="statusVariant(node.status)" :label="statusText(node.status)" />
            </td>
            <td class="px-4 py-3">
              <div class="flex flex-wrap gap-1 max-w-[220px]">
                <span
                  v-for="rule in parseRulesList(node.route_rules_json).slice(0, 2)"
                  :key="rule"
                  class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[11px] text-[var(--ink-secondary)] whitespace-nowrap"
                >
                  {{ rule }}
                </span>
                <span
                  v-if="parseRulesList(node.route_rules_json).length > 2"
                  class="px-1.5 py-0.5 text-[11px] font-mono-code text-[var(--ink-subtle)]"
                >
                  +{{ parseRulesList(node.route_rules_json).length - 2 }}
                </span>
                <span v-if="parseRulesList(node.route_rules_json).length === 0" class="text-[var(--ink-subtle)]">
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
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-1.5" @click.stop>
              <button
                @click="emit('toggle', node)"
                :class="node.status === 'connected' ? 'btn-ghost' : 'btn-primary'"
                class="px-2.5 py-1 text-xs cursor-pointer"
              >
                {{ node.status === 'connected' ? '停止' : '启动' }}
              </button>
              <button @click="emit('select', node)" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">
                详情
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
