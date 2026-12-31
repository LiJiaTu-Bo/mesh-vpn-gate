<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ProtocolIcon from '../components/ProtocolIcon.vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { User, VPNNode } from '../types'
import { driverLabel, userInitial } from '../utils/format'

const props = defineProps<{
  users: User[]
  vpns: VPNNode[]
  currentUserId?: number
  initialSearch?: string
}>()

const emit = defineEmits<{
  create: []
  'assign-perm': [user: User]
  'save-perm': [user: User, nodeIds: number[]]
  'toggle-status': [user: User]
}>()

const search = ref(props.initialSearch || '')
const roleFilter = ref<'all' | 'admin' | 'user'>('all')
const statusFilter = ref<'all' | 'active' | 'disabled'>('all')

const selectedUserId = ref<number | null>(null)
const draftNodeIds = ref<number[]>([])
const saving = ref(false)

watch(
  () => props.initialSearch,
  (val) => {
    if (typeof val === 'string' && val) search.value = val
  }
)

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return props.users.filter((u) => {
    const okQ = !q || u.username.toLowerCase().includes(q) || (u.display_name || '').toLowerCase().includes(q)
    const okRole = roleFilter.value === 'all' || u.role === roleFilter.value
    const okStatus = statusFilter.value === 'all' || u.status === statusFilter.value
    return okQ && okRole && okStatus
  })
})

const selectedUser = computed<User | null>(() => {
  if (!selectedUserId.value) return null
  return props.users.find((u) => u.id === selectedUserId.value) || null
})

watch(
  () => props.users,
  (list) => {
    if (!selectedUserId.value && list.length > 0) {
      const firstMember = list.find((u) => u.role !== 'admin') || list[0]
      selectedUserId.value = firstMember.id
      draftNodeIds.value = [...(firstMember.vpn_node_ids || [])]
    }
  },
  { immediate: true }
)

function selectUser(u: User) {
  selectedUserId.value = u.id
  draftNodeIds.value = [...(u.vpn_node_ids || [])]
}

function toggleNode(id: number) {
  const idx = draftNodeIds.value.indexOf(id)
  if (idx >= 0) draftNodeIds.value.splice(idx, 1)
  else draftNodeIds.value.push(id)
}

function selectAllNodes() {
  draftNodeIds.value = props.vpns.map((v) => v.id)
}

function clearAllNodes() {
  draftNodeIds.value = []
}

async function savePanel() {
  if (!selectedUser.value || selectedUser.value.role === 'admin') return
  saving.value = true
  try {
    emit('save-perm', selectedUser.value, [...draftNodeIds.value])
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="space-y-4">
    <!-- 顶部工具栏 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1 min-w-[260px]">
        <div class="relative w-full max-w-[240px]">
          <svg class="w-3.5 h-3.5 text-[var(--ink-subtle)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path stroke-linecap="round" d="M20 20l-3.5-3.5" />
          </svg>
          <input
            v-model="search"
            type="search"
            aria-label="搜索成员"
            placeholder="搜索用户名或姓名…"
            class="field-control w-full h-[34px] pl-8 pr-3 text-xs"
          />
        </div>

        <div class="seg-track flex items-center gap-0.5 text-xs">
          <button @click="roleFilter = 'all'" :class="roleFilter === 'all' ? 'seg-item-active' : 'seg-item'" class="px-2.5 py-1 cursor-pointer">全部</button>
          <button @click="roleFilter = 'admin'" :class="roleFilter === 'admin' ? 'seg-item-active' : 'seg-item'" class="px-2.5 py-1 cursor-pointer">管理员</button>
          <button @click="roleFilter = 'user'" :class="roleFilter === 'user' ? 'seg-item-active' : 'seg-item'" class="px-2.5 py-1 cursor-pointer">普通成员</button>
        </div>

        <select v-model="statusFilter" aria-label="状态筛选" class="field-control h-[34px] px-2.5 text-xs cursor-pointer">
          <option value="all">全部状态</option>
          <option value="active">正常</option>
          <option value="disabled">已禁用</option>
        </select>

        <span class="text-xs text-[var(--ink-subtle)] font-mono-code">
          {{ filtered.length }} / {{ users.length }}
        </span>
      </div>

      <button
        @click="emit('create')"
        class="btn-brand h-[34px] px-3.5 text-xs font-semibold whitespace-nowrap cursor-pointer inline-flex items-center gap-1.5"
      >
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
          <path stroke-linecap="round" d="M12 5v14M5 12h14" />
        </svg>
        <span>新增成员</span>
      </button>
    </div>

    <!-- 主布局：xl+ 左 55% 列表 + 右 45% 常驻授权面板 -->
    <div class="grid grid-cols-1 xl:grid-cols-12 gap-4 items-start">
      <div class="xl:col-span-7 panel overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
            <tr>
              <th class="px-4 py-2.5">成员</th>
              <th class="px-4 py-2.5">角色</th>
              <th class="px-4 py-2.5">授权节点</th>
              <th class="px-4 py-2.5">状态</th>
              <th class="px-4 py-2.5 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
            <tr v-if="filtered.length === 0">
              <td colspan="5" class="px-4 py-12 text-center text-[var(--ink-muted)]">暂无匹配成员</td>
            </tr>
            <tr
              v-for="u in filtered"
              :key="u.id"
              @click="selectUser(u)"
              :class="selectedUserId === u.id ? 'bg-[var(--intent-primary-soft)]' : 'row-hover'"
              class="cursor-pointer transition-colors"
            >
              <td class="px-4 py-3">
                <div class="flex items-center gap-3">
                  <div class="w-8 h-8 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] flex items-center justify-center font-semibold text-xs shrink-0">
                    {{ userInitial(u) }}
                  </div>
                  <div class="min-w-0">
                    <div class="font-semibold text-[13px] text-[var(--ink-primary)] truncate">{{ u.display_name || u.username }}</div>
                    <div class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ u.username }}</div>
                  </div>
                </div>
              </td>
              <td class="px-4 py-3 whitespace-nowrap">
                <StatusBadge :variant="u.role === 'admin' ? 'info' : 'neutral'" :label="u.role === 'admin' ? '管理员' : '普通成员'" />
              </td>
              <td class="px-4 py-3 font-mono-code text-[var(--ink-secondary)] whitespace-nowrap">
                {{ u.role === 'admin' ? `全部 (${vpns.length})` : `${u.vpn_node_ids?.length || 0} 个` }}
              </td>
              <td class="px-4 py-3 whitespace-nowrap" @click.stop>
                <button
                  type="button"
                  role="switch"
                  :aria-checked="u.status === 'active'"
                  :aria-label="`${u.username} 启用状态`"
                  :disabled="u.id === currentUserId"
                  @click="emit('toggle-status', u)"
                  :class="u.status === 'active' ? 'bg-[var(--intent-success)]' : 'bg-[var(--border-strong)]'"
                  class="relative inline-flex h-[20px] w-[36px] shrink-0 rounded-full transition-colors cursor-pointer disabled:opacity-45 disabled:cursor-not-allowed"
                >
                  <span
                    :class="u.status === 'active' ? 'translate-x-[18px]' : 'translate-x-[2px]'"
                    class="inline-block h-[16px] w-[16px] mt-[2px] rounded-full bg-white shadow transition-transform"
                  ></span>
                </button>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap space-x-1.5" @click.stop>
                <button
                  v-if="u.role !== 'admin'"
                  @click="emit('assign-perm', u)"
                  class="btn-primary h-[28px] px-2.5 text-xs cursor-pointer xl:hidden"
                >
                  授权
                </button>
                <button
                  v-if="u.role !== 'admin'"
                  @click="selectUser(u)"
                  class="hidden xl:inline-flex btn-ghost h-[28px] px-2.5 text-xs items-center cursor-pointer"
                >
                  授权
                </button>
                <span v-else class="text-[11px] text-[var(--ink-subtle)]">内置全权</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 右侧常驻授权面板（xl+ 显示） -->
      <div class="hidden xl:flex xl:col-span-5 panel flex-col sticky top-[76px] overflow-hidden">
        <div v-if="!selectedUser" class="p-10 text-center text-xs text-[var(--ink-subtle)]">
          请从左侧选择一名成员以管理节点授权
        </div>

        <template v-else>
          <div class="px-5 py-4 border-b border-[var(--border-subtle)] flex items-center justify-between gap-3">
            <div class="min-w-0">
              <h3 class="text-[14px] font-semibold text-[var(--ink-primary)] truncate">
                授权节点 · {{ selectedUser.display_name || selectedUser.username }}
              </h3>
              <p class="font-mono-code text-[11px] text-[var(--ink-subtle)] mt-0.5">{{ selectedUser.username }}</p>
            </div>
            <StatusBadge
              :variant="selectedUser.role === 'admin' ? 'info' : 'neutral'"
              :label="selectedUser.role === 'admin' ? '管理员' : '普通成员'"
            />
          </div>

          <div v-if="selectedUser.role === 'admin'" class="p-6 text-xs text-[var(--ink-muted)] leading-relaxed">
            管理员账号默认拥有全部 VPN 节点的访问与管理权限，无需单独分配节点。
          </div>

          <template v-else>
            <div class="p-4 space-y-3">
              <div class="px-3 py-2 rounded-lg bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-[var(--intent-warning-text)] text-[11.5px] flex items-start gap-2">
                <svg class="w-4 h-4 shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v4m0 4h.01M10.3 3.9L1.8 18.2A2 2 0 003.5 21h17a2 2 0 001.7-2.8L13.7 3.9a2 2 0 00-3.4 0z" />
                </svg>
                <span>保存后，被撤销的节点权限将立即断开该成员的活跃隧道（即时踢线）。</span>
              </div>

              <div class="flex items-center justify-between text-xs">
                <span class="text-[var(--ink-muted)] font-mono-code">已勾选 {{ draftNodeIds.length }} / {{ vpns.length }}</span>
                <div class="space-x-2">
                  <button type="button" @click="selectAllNodes" class="text-[var(--intent-primary-text)] hover:underline cursor-pointer">全选</button>
                  <button type="button" @click="clearAllNodes" class="text-[var(--ink-muted)] hover:underline cursor-pointer">清空</button>
                </div>
              </div>

              <div class="space-y-2 max-h-[360px] overflow-y-auto pr-1">
                <div v-if="vpns.length === 0" class="py-8 text-center text-xs text-[var(--ink-subtle)]">
                  暂无可授权的 VPN 节点
                </div>
                <label
                  v-for="node in vpns"
                  :key="node.id"
                  :class="
                    draftNodeIds.includes(node.id)
                      ? 'bg-[var(--intent-primary-soft)] border-[var(--intent-primary-border)]'
                      : 'bg-[var(--surface-panel)] border-[var(--border-subtle)] hover:bg-[var(--surface-hover)]'
                  "
                  class="flex items-center gap-3 p-2.5 rounded-lg border cursor-pointer transition-colors"
                >
                  <input
                    type="checkbox"
                    :checked="draftNodeIds.includes(node.id)"
                    @change="toggleNode(node.id)"
                    class="w-4 h-4 rounded accent-[var(--intent-primary)] cursor-pointer shrink-0"
                  />
                  <ProtocolIcon :driver="node.driver_type" />
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <span class="text-xs font-semibold text-[var(--ink-primary)] truncate">{{ node.name }}</span>
                      <span v-if="node.project_code" class="font-mono-code text-[10px] text-[var(--ink-subtle)]">{{ node.project_code }}</span>
                    </div>
                    <div class="font-mono-code text-[10.5px] text-[var(--ink-subtle)] truncate">
                      {{ driverLabel(node.driver_type) }} · {{ node.internal_proxy_addr || '等待上报' }}
                    </div>
                  </div>
                </label>
              </div>
            </div>

            <div class="px-5 py-3 border-t border-[var(--border-subtle)] bg-[var(--surface-subtle)]/40 flex items-center justify-end gap-2">
              <button
                type="button"
                @click="selectUser(selectedUser)"
                class="btn-ghost h-[34px] px-3 text-xs cursor-pointer"
              >
                重置
              </button>
              <button
                type="button"
                :disabled="saving"
                @click="savePanel"
                class="btn-brand h-[34px] px-4 text-xs font-semibold cursor-pointer disabled:opacity-50"
              >
                {{ saving ? '保存中…' : '保存授权' }}
              </button>
            </div>
          </template>
        </template>
      </div>
    </div>
  </section>
</template>
