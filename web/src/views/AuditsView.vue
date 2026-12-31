<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { AuditEventFilter, AuditLog } from '../types'
import {
  auditEventClass,
  auditEventLabel,
  auditSummary,
  exportAuditsCsv,
  formatBytes,
  formatDateTime,
} from '../utils/format'

const props = defineProps<{
  audits: AuditLog[]
  initialSearch?: string
}>()

const eventFilter = ref<AuditEventFilter>('all')
const rangeFilter = ref<'all' | '24h' | '7d' | '30d'>('all')
const search = ref(props.initialSearch || '')
const page = ref(1)
const pageSize = 20

watch(
  () => props.initialSearch,
  (val) => {
    if (typeof val === 'string' && val) {
      search.value = val
      page.value = 1
    }
  }
)

watch([eventFilter, rangeFilter, search], () => {
  page.value = 1
})

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  const now = Date.now()
  const cutoff =
    rangeFilter.value === '24h'
      ? now - 24 * 3600 * 1000
      : rangeFilter.value === '7d'
        ? now - 7 * 24 * 3600 * 1000
        : rangeFilter.value === '30d'
          ? now - 30 * 24 * 3600 * 1000
          : 0

  return props.audits.filter((a) => {
    if (eventFilter.value !== 'all' && a.event_type !== eventFilter.value) return false
    if (cutoff > 0) {
      const ts = new Date(a.created_at).getTime()
      if (!Number.isNaN(ts) && ts < cutoff) return false
    }
    if (q) {
      const hay = `${a.username} ${a.vpn_name} ${a.target_addr} ${a.client_ip} ${a.event_type}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(filtered.value.length / pageSize)))
const paged = computed(() => {
  const start = (page.value - 1) * pageSize
  return filtered.value.slice(start, start + pageSize)
})

const stats = computed(() => ({
  total: props.audits.length,
  logins: props.audits.filter((a) => a.event_type === 'login').length,
  dials: props.audits.filter((a) => a.event_type === 'dial').length,
  traffic: props.audits.reduce((s, a) => s + (a.bytes_up || 0) + (a.bytes_down || 0), 0),
}))

function resetFilters() {
  eventFilter.value = 'all'
  rangeFilter.value = 'all'
  search.value = ''
  page.value = 1
}
</script>

<template>
  <section class="space-y-4">
    <!-- 顶部 4 项统计卡 -->
    <div class="grid grid-cols-2 xl:grid-cols-4 gap-3.5">
      <div class="panel p-4 space-y-1">
        <div class="text-[11px] text-[var(--ink-muted)]">事件总数</div>
        <div class="font-mono-code text-[22px] font-bold text-[var(--ink-primary)]">{{ stats.total }}</div>
      </div>
      <div class="panel p-4 space-y-1">
        <div class="text-[11px] text-[var(--ink-muted)]">登录认证</div>
        <div class="font-mono-code text-[22px] font-bold text-[var(--intent-success-text)]">{{ stats.logins }}</div>
      </div>
      <div class="panel p-4 space-y-1">
        <div class="text-[11px] text-[var(--ink-muted)]">流量转发</div>
        <div class="font-mono-code text-[22px] font-bold text-[var(--intent-info-cyan)]">{{ stats.dials }}</div>
      </div>
      <div class="panel p-4 space-y-1">
        <div class="text-[11px] text-[var(--ink-muted)]">记录流量合计</div>
        <div class="font-mono-code text-[22px] font-bold text-[var(--ink-primary)]">{{ formatBytes(stats.traffic) }}</div>
      </div>
    </div>

    <!-- 筛选栏 -->
    <div class="panel p-3.5 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1 min-w-[260px]">
        <select v-model="eventFilter" aria-label="事件类型" class="field-control h-[34px] px-2.5 text-xs cursor-pointer">
          <option value="all">全部事件</option>
          <option value="dial">流量转发</option>
          <option value="login">登录认证</option>
          <option value="logout">会话登出</option>
          <option value="admin_change">权限/配置变更</option>
        </select>

        <select v-model="rangeFilter" aria-label="时间范围" class="field-control h-[34px] px-2.5 text-xs cursor-pointer">
          <option value="all">全部时间</option>
          <option value="24h">近 24 小时</option>
          <option value="7d">近 7 天</option>
          <option value="30d">近 30 天</option>
        </select>

        <div class="relative flex-1 max-w-[280px] min-w-[180px]">
          <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path stroke-linecap="round" d="M20 20l-3.5-3.5" />
          </svg>
          <input
            v-model="search"
            type="search"
            aria-label="搜索审计日志"
            placeholder="搜索用户、目标、节点或 IP…"
            class="field-control w-full h-[34px] pl-8 pr-3 text-xs"
          />
        </div>

        <button @click="resetFilters" class="btn-ghost h-[34px] px-2.5 text-xs cursor-pointer">
          重置筛选
        </button>
      </div>

      <button
        @click="exportAuditsCsv(filtered)"
        :disabled="filtered.length === 0"
        class="btn-ghost h-[34px] px-3 text-xs font-medium inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-45"
      >
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" d="M12 3v12m0 0l4-4m-4 4l-4-4M4 19h16" />
        </svg>
        <span>导出 CSV</span>
      </button>
    </div>

    <!-- 日志表 -->
    <div class="panel overflow-x-auto">
      <table class="w-full text-left border-collapse text-xs">
        <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-2.5">时间</th>
            <th class="px-4 py-2.5">用户</th>
            <th class="px-4 py-2.5">事件类型</th>
            <th class="px-4 py-2.5">详情</th>
            <th class="px-4 py-2.5">目标地址</th>
            <th class="px-4 py-2.5">流量</th>
            <th class="px-4 py-2.5 text-right">客户端 IP</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)] text-[var(--ink-secondary)]">
          <tr v-if="paged.length === 0">
            <td colspan="7" class="px-4 py-12 text-center text-[var(--ink-muted)]">暂无匹配的审计记录</td>
          </tr>
          <tr v-for="a in paged" :key="a.id" class="row-hover">
            <td class="px-4 py-2.5 whitespace-nowrap font-mono-code text-[11px] text-[var(--ink-subtle)]">
              {{ formatDateTime(a.created_at) }}
            </td>
            <td class="px-4 py-2.5 whitespace-nowrap">
              <div class="flex items-center gap-2">
                <span class="w-6 h-6 rounded-md bg-[var(--surface-subtle)] border border-[var(--border-subtle)] text-[10px] font-semibold text-[var(--ink-secondary)] flex items-center justify-center shrink-0">
                  {{ (a.username || 'S').slice(0, 1).toUpperCase() }}
                </span>
                <span class="font-medium text-[var(--ink-primary)]">{{ a.username || 'system' }}</span>
              </div>
            </td>
            <td class="px-4 py-2.5 whitespace-nowrap">
              <span :class="auditEventClass(a.event_type)" class="inline-block px-2 py-0.5 rounded-full border text-[10.5px] font-semibold whitespace-nowrap">
                {{ auditEventLabel(a.event_type) }}
              </span>
            </td>
            <td class="px-4 py-2.5 max-w-[260px] truncate">{{ auditSummary(a) }}</td>
            <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">{{ a.target_addr || '—' }}</td>
            <td class="px-4 py-2.5 font-mono-code whitespace-nowrap">
              <template v-if="(a.bytes_up || 0) + (a.bytes_down || 0) > 0">
                ↑ {{ formatBytes(a.bytes_up) }} / ↓ {{ formatBytes(a.bytes_down) }}
              </template>
              <span v-else class="text-[var(--ink-subtle)]">—</span>
            </td>
            <td class="px-4 py-2.5 text-right font-mono-code text-[var(--ink-subtle)] whitespace-nowrap">
              {{ a.client_ip || '—' }}
            </td>
          </tr>
        </tbody>
      </table>

      <!-- 分页栏 -->
      <div
        v-if="filtered.length > 0"
        class="px-4 py-3 border-t border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--ink-muted)]"
      >
        <span class="font-mono-code">
          显示 {{ (page - 1) * pageSize + 1 }}–{{ Math.min(page * pageSize, filtered.length) }} / 共 {{ filtered.length }} 条
        </span>
        <div class="flex items-center gap-1.5">
          <button
            @click="page = Math.max(1, page - 1)"
            :disabled="page <= 1"
            class="btn-ghost h-[28px] px-2.5 text-xs cursor-pointer disabled:opacity-40"
          >
            上一页
          </button>
          <span class="px-2 font-mono-code text-[var(--ink-primary)]">{{ page }} / {{ totalPages }}</span>
          <button
            @click="page = Math.min(totalPages, page + 1)"
            :disabled="page >= totalPages"
            class="btn-ghost h-[28px] px-2.5 text-xs cursor-pointer disabled:opacity-40"
          >
            下一页
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
