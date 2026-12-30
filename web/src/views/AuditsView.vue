<script setup lang="ts">
import { computed, ref } from 'vue'
import type { AuditEventFilter, AuditLog } from '../types'
import { auditEventClass, formatBytes, formatTime } from '../utils/format'

const props = defineProps<{ audits: AuditLog[] }>()

const eventFilter = ref<AuditEventFilter>('all')

const filtered = computed(() => {
  if (eventFilter.value === 'all') return props.audits
  return props.audits.filter((a) => a.event_type === eventFilter.value)
})
</script>

<template>
  <section class="space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button
            @click="eventFilter = 'all'"
            :class="eventFilter === 'all' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            全部
          </button>
          <button
            @click="eventFilter = 'dial'"
            :class="eventFilter === 'dial' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            代理转发
          </button>
          <button
            @click="eventFilter = 'login'"
            :class="eventFilter === 'login' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            账号登录
          </button>
          <button
            @click="eventFilter = 'admin_change'"
            :class="eventFilter === 'admin_change' ? 'seg-item-active' : 'seg-item'"
            class="px-2.5 py-1 whitespace-nowrap cursor-pointer"
          >
            权限变更
          </button>
        </div>
        <span class="text-xs text-[var(--ink-subtle)] font-mono-code">
          显示 {{ filtered.length }} / 共 {{ audits.length }}
        </span>
      </div>
      <span class="text-xs text-[var(--ink-subtle)]">最近 200 条记录</span>
    </div>

    <div class="panel overflow-x-auto">
      <table class="w-full text-left border-collapse text-xs">
        <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-2.5">时间</th>
            <th class="px-4 py-2.5">用户</th>
            <th class="px-4 py-2.5">事件</th>
            <th class="px-4 py-2.5">VPN 节点</th>
            <th class="px-4 py-2.5">目标地址</th>
            <th class="px-4 py-2.5">上行 / 下行</th>
            <th class="px-4 py-2.5">来源 IP</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)] text-[var(--ink-secondary)]">
          <tr v-if="filtered.length === 0">
            <td colspan="7" class="px-4 py-12 text-center text-[var(--ink-muted)]">暂无审计记录</td>
          </tr>
          <tr v-for="a in filtered" :key="a.id" class="row-hover">
            <td class="px-4 py-2.5 whitespace-nowrap font-mono-code text-[var(--ink-subtle)]">{{ formatTime(a.created_at) }}</td>
            <td class="px-4 py-2.5 font-medium text-[var(--ink-primary)] whitespace-nowrap">{{ a.username }}</td>
            <td class="px-4 py-2.5 whitespace-nowrap">
              <span :class="auditEventClass(a.event_type)" class="inline-block px-2 py-0.5 rounded border font-mono-code text-[11px] font-medium whitespace-nowrap">
                {{ a.event_type }}
              </span>
            </td>
            <td class="px-4 py-2.5 whitespace-nowrap">{{ a.vpn_name || '-' }}</td>
            <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">{{ a.target_addr || '-' }}</td>
            <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">{{ formatBytes(a.bytes_up) }} / {{ formatBytes(a.bytes_down) }}</td>
            <td class="px-4 py-2.5 font-mono-code text-[var(--ink-subtle)] whitespace-nowrap">{{ a.client_ip }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
