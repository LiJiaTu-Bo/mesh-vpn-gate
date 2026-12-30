<script setup lang="ts">
import { computed, ref } from 'vue'
import StatusBadge from '../components/StatusBadge.vue'
import type { User } from '../types'
import { userInitial } from '../utils/format'

const props = defineProps<{
  users: User[]
  currentUserId?: number
}>()

const emit = defineEmits<{
  create: []
  'assign-perm': [user: User]
  'toggle-status': [user: User]
}>()

const search = ref('')

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return props.users.filter(
    (u) => !q || u.username.toLowerCase().includes(q) || (u.display_name || '').toLowerCase().includes(q)
  )
})
</script>

<template>
  <section class="space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5 flex-1 min-w-[220px]">
        <input
          v-model="search"
          type="search"
          aria-label="搜索成员"
          placeholder="搜索用户名或姓名..."
          class="field-control w-full max-w-[240px] px-3 py-1.5 text-xs"
        />
        <span class="text-xs text-[var(--ink-subtle)] font-mono-code">
          显示 {{ filtered.length }} / 共 {{ users.length }}
        </span>
      </div>
      <button @click="emit('create')" class="btn-primary px-3.5 py-1.5 text-xs font-medium whitespace-nowrap cursor-pointer">
        新增成员
      </button>
    </div>

    <div class="panel overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead class="bg-[var(--table-header-bg)] border-b border-[var(--border-subtle)] text-[11px] font-medium text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-2.5">成员</th>
            <th class="px-4 py-2.5">角色</th>
            <th class="px-4 py-2.5">状态</th>
            <th class="px-4 py-2.5">已授权节点</th>
            <th class="px-4 py-2.5 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)] text-xs">
          <tr v-if="filtered.length === 0">
            <td colspan="5" class="px-4 py-12 text-center text-[var(--ink-muted)]">暂无匹配成员</td>
          </tr>
          <tr v-for="u in filtered" :key="u.id" class="row-hover">
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <div class="w-7 h-7 rounded-md bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] flex items-center justify-center font-semibold text-xs shrink-0">
                  {{ userInitial(u) }}
                </div>
                <div class="min-w-0">
                  <div class="font-medium text-[13px] text-[var(--ink-primary)] truncate">{{ u.display_name || u.username }}</div>
                  <div class="font-mono-code text-[11px] text-[var(--ink-subtle)]">{{ u.username }}</div>
                </div>
              </div>
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <StatusBadge :variant="u.role === 'admin' ? 'info' : 'neutral'" :label="u.role === 'admin' ? '管理员' : '普通成员'" />
            </td>
            <td class="px-4 py-3 whitespace-nowrap">
              <StatusBadge :variant="u.status === 'active' ? 'success' : 'danger'" :label="u.status === 'active' ? '正常' : '已禁用'" />
            </td>
            <td class="px-4 py-3 font-mono-code text-[var(--ink-secondary)] whitespace-nowrap">
              {{ u.role === 'admin' ? '全部节点' : `${u.vpn_node_ids?.length || 0} 个` }}
            </td>
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-1.5">
              <button
                v-if="u.role !== 'admin'"
                @click="emit('assign-perm', u)"
                class="btn-primary px-2.5 py-1 text-xs cursor-pointer"
              >
                授权 VPN
              </button>
              <button
                v-if="u.id !== currentUserId"
                @click="emit('toggle-status', u)"
                class="btn-ghost px-2.5 py-1 text-xs cursor-pointer"
              >
                {{ u.status === 'active' ? '禁用' : '启用' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
