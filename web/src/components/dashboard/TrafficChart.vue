<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, type TrafficPoint } from '../../api'
import type { AuditLog } from '../../types'
import { formatBytes } from '../../utils/format'

const props = defineProps<{
  audits: AuditLog[]
}>()

type RangeKey = '1h' | '24h' | '7d'
const range = ref<RangeKey>('24h')
const remoteSeries = ref<TrafficPoint[] | null>(null)
const dataSource = ref<'api' | 'audit' | 'empty'>('audit')
const hoverIdx = ref<number | null>(null)

function buildFromAudits(r: RangeKey): TrafficPoint[] {
  const now = Date.now()
  const buckets = r === '1h' ? 12 : r === '24h' ? 12 : 7
  const stepMs =
    r === '1h' ? 5 * 60 * 1000 : r === '24h' ? 2 * 3600 * 1000 : 24 * 3600 * 1000
  const start = now - buckets * stepMs

  const points: TrafficPoint[] = Array.from({ length: buckets }, (_, i) => {
    const t = new Date(start + (i + 1) * stepMs)
    const pad = (n: number) => String(n).padStart(2, '0')
    const label =
      r === '7d' ? `${t.getMonth() + 1}/${t.getDate()}` : `${pad(t.getHours())}:${pad(t.getMinutes())}`
    return { ts: t.toISOString(), label, bytes_up: 0, bytes_down: 0 }
  })

  for (const log of props.audits) {
    const ts = new Date(log.created_at).getTime()
    if (Number.isNaN(ts) || ts < start || ts > now + stepMs) continue
    const idx = Math.min(buckets - 1, Math.max(0, Math.floor((ts - start) / stepMs)))
    points[idx].bytes_up += log.bytes_up || 0
    points[idx].bytes_down += log.bytes_down || 0
  }
  return points
}

async function loadSeries() {
  try {
    const res = await api.getTrafficSeries(range.value)
    if (Array.isArray(res.items) && res.items.length > 0) {
      remoteSeries.value = res.items
      dataSource.value = 'api'
      return
    }
  } catch {
    // 后端暂未提供专用时序接口时降级为审计日志聚合
  }
  remoteSeries.value = null
  const fallback = buildFromAudits(range.value)
  const hasTraffic = fallback.some((p) => p.bytes_up > 0 || p.bytes_down > 0)
  dataSource.value = hasTraffic ? 'audit' : 'empty'
}

watch([range, () => props.audits], loadSeries, { immediate: true })

const series = computed<TrafficPoint[]>(() => {
  if (remoteSeries.value && remoteSeries.value.length > 0) return remoteSeries.value
  return buildFromAudits(range.value)
})

const W = 680
const H = 220
const PAD = { top: 18, right: 16, bottom: 28, left: 56 }
const plotW = W - PAD.left - PAD.right
const plotH = H - PAD.top - PAD.bottom

const maxVal = computed(() => {
  let m = 0
  for (const p of series.value) {
    if (p.bytes_up > m) m = p.bytes_up
    if (p.bytes_down > m) m = p.bytes_down
  }
  return m > 0 ? m * 1.15 : 1024
})

function xOf(i: number): number {
  const n = series.value.length
  if (n <= 1) return PAD.left + plotW / 2
  return PAD.left + (i / (n - 1)) * plotW
}

function yOf(val: number): number {
  return PAD.top + plotH - (val / maxVal.value) * plotH
}

function linePath(key: 'bytes_up' | 'bytes_down'): string {
  return series.value
    .map((p, i) => `${i === 0 ? 'M' : 'L'} ${xOf(i).toFixed(1)} ${yOf(p[key]).toFixed(1)}`)
    .join(' ')
}

function areaPath(key: 'bytes_up' | 'bytes_down'): string {
  if (series.value.length === 0) return ''
  const baseY = (PAD.top + plotH).toFixed(1)
  const firstX = xOf(0).toFixed(1)
  const lastX = xOf(series.value.length - 1).toFixed(1)
  return `${linePath(key)} L ${lastX} ${baseY} L ${firstX} ${baseY} Z`
}

const yTicks = computed(() => [0, 0.5, 1].map((r) => ({ y: yOf(maxVal.value * r), label: formatBytes(maxVal.value * r) })))
const xLabels = computed(() => {
  const n = series.value.length
  if (n === 0) return []
  const step = Math.max(1, Math.floor(n / 6))
  return series.value
    .map((p, i) => ({ i, x: xOf(i), label: p.label }))
    .filter((_, i) => i % step === 0 || i === n - 1)
})

const activePoint = computed(() => (hoverIdx.value !== null ? series.value[hoverIdx.value] : null))
</script>

<template>
  <div class="panel p-4 sm:p-5 flex flex-col gap-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5 min-w-0">
        <h2 class="text-[13.5px] font-semibold text-[var(--ink-primary)]">网关流量趋势</h2>
        <span
          class="px-1.5 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] text-[10px] font-mono-code text-[var(--ink-subtle)]"
        >
          {{ dataSource === 'api' ? '实时指标' : dataSource === 'audit' ? '审计聚合' : '暂无记录' }}
        </span>
      </div>

      <div class="flex items-center gap-3">
        <div class="hidden sm:flex items-center gap-3 text-[11px] text-[var(--ink-muted)]">
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2 h-2 rounded-full bg-[#3B82F6]"></span>上行
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2 h-2 rounded-full bg-[#10B981]"></span>下行
          </span>
        </div>

        <div class="seg-track flex items-center gap-0.5 text-[11px]">
          <button
            v-for="r in (['1h', '24h', '7d'] as const)"
            :key="r"
            @click="range = r"
            :class="range === r ? 'seg-item-active' : 'seg-item'"
            class="px-2 py-0.5 font-mono-code cursor-pointer uppercase"
          >
            {{ r }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="dataSource === 'empty'" class="h-[220px] rounded-lg border border-dashed border-[var(--border-default)] flex flex-col items-center justify-center gap-1.5 text-center px-4">
      <svg class="w-7 h-7 text-[var(--ink-subtle)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M3 17l5-5 4 4 8-8" />
        <path stroke-linecap="round" d="M3 20h18" />
      </svg>
      <div class="text-xs font-medium text-[var(--ink-secondary)]">当前时间范围内暂无流量记录</div>
      <div class="text-[11px] text-[var(--ink-subtle)]">产生代理转发审计事件后将自动按时间桶绘制</div>
    </div>

    <div v-else class="relative w-full">
      <svg :viewBox="`0 0 ${W} ${H}`" class="w-full h-[220px] overflow-visible" @mouseleave="hoverIdx = null">
        <defs>
          <linearGradient id="mg-up-fill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#3B82F6" stop-opacity="0.22" />
            <stop offset="100%" stop-color="#3B82F6" stop-opacity="0.01" />
          </linearGradient>
          <linearGradient id="mg-down-fill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#10B981" stop-opacity="0.22" />
            <stop offset="100%" stop-color="#10B981" stop-opacity="0.01" />
          </linearGradient>
        </defs>

        <!-- 水平虚线网格 -->
        <g v-for="t in yTicks" :key="t.label">
          <line
            :x1="PAD.left"
            :x2="W - PAD.right"
            :y1="t.y"
            :y2="t.y"
            stroke="currentColor"
            class="text-[var(--border-subtle)]"
            stroke-dasharray="3 4"
          />
          <text
            :x="PAD.left - 8"
            :y="t.y + 3.5"
            text-anchor="end"
            class="fill-[var(--ink-subtle)] text-[10px] font-mono-code"
          >
            {{ t.label }}
          </text>
        </g>

        <!-- 面积与曲线 -->
        <path :d="areaPath('bytes_down')" fill="url(#mg-down-fill)" />
        <path :d="areaPath('bytes_up')" fill="url(#mg-up-fill)" />
        <path :d="linePath('bytes_down')" fill="none" stroke="#10B981" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
        <path :d="linePath('bytes_up')" fill="none" stroke="#3B82F6" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />

        <!-- X 轴刻度 -->
        <text
          v-for="xl in xLabels"
          :key="xl.i"
          :x="xl.x"
          :y="H - 6"
          text-anchor="middle"
          class="fill-[var(--ink-subtle)] text-[10px] font-mono-code"
        >
          {{ xl.label }}
        </text>

        <!-- Hover 引导线与热区 -->
        <line
          v-if="hoverIdx !== null"
          :x1="xOf(hoverIdx)"
          :x2="xOf(hoverIdx)"
          :y1="PAD.top"
          :y2="PAD.top + plotH"
          stroke="currentColor"
          class="text-[var(--border-strong)]"
          stroke-dasharray="3 3"
        />
        <g v-for="(p, i) in series" :key="i">
          <rect
            :x="xOf(i) - plotW / Math.max(series.length, 1) / 2"
            :y="PAD.top"
            :width="plotW / Math.max(series.length, 1)"
            :height="plotH"
            fill="transparent"
            @mouseenter="hoverIdx = i"
          />
          <circle
            v-if="hoverIdx === i"
            :cx="xOf(i)"
            :cy="yOf(p.bytes_up)"
            r="3.5"
            fill="#3B82F6"
            stroke="var(--surface-panel)"
            stroke-width="2"
          />
          <circle
            v-if="hoverIdx === i"
            :cx="xOf(i)"
            :cy="yOf(p.bytes_down)"
            r="3.5"
            fill="#10B981"
            stroke="var(--surface-panel)"
            stroke-width="2"
          />
        </g>
      </svg>

      <!-- Tooltip -->
      <div
        v-if="activePoint && hoverIdx !== null"
        :style="{ left: `${Math.min(72, Math.max(4, (xOf(hoverIdx) / W) * 100))}%` }"
        class="absolute top-2 pointer-events-none px-2.5 py-1.5 rounded-lg bg-[var(--surface-elevated)] border border-[var(--border-default)] shadow-panel text-[11px] font-mono-code space-y-0.5 z-10"
      >
        <div class="text-[var(--ink-subtle)]">{{ activePoint.label }}</div>
        <div class="text-[#3B82F6]">↑ {{ formatBytes(activePoint.bytes_up) }}</div>
        <div class="text-[#10B981]">↓ {{ formatBytes(activePoint.bytes_down) }}</div>
      </div>
    </div>
  </div>
</template>
