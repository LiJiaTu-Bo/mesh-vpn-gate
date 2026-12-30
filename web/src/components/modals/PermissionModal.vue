<script setup lang="ts">
import { ref, watch } from 'vue'
import BaseModal from '../BaseModal.vue'
import StatusBadge from '../StatusBadge.vue'
import type { User, VPNNode } from '../../types'
import { driverLabel, statusText, statusVariant } from '../../utils/format'

const props = defineProps<{
  user: User | null
  vpns: VPNNode[]
}>()

const emit = defineEmits<{
  close: []
  save: [user: User, nodeIds: number[]]
}>()

const selectedIds = ref<number[]>([])

watch(
  () => props.user,
  (u) => {
    selectedIds.value = u ? [...(u.vpn_node_ids || [])] : []
  },
  { immediate: true }
)

function handleSave() {
  if (!props.user) return
  emit('save', props.user, selectedIds.value)
}
</script>

<template>
  <BaseModal
    :open="Boolean(user)"
    :title="user ? `授权 VPN：${user.display_name || user.username}` : '授权 VPN'"
    subtitle="取消勾选后网关将立即断开对应活跃隧道"
    max-width="max-w-md"
    @close="emit('close')"
  >
    <div class="divide-y divide-[var(--border-subtle)] border border-[var(--border-subtle)] rounded-lg overflow-hidden">
      <div v-if="vpns.length === 0" class="px-4 py-8 text-center text-xs text-[var(--ink-muted)]">
        暂无可授权的 VPN 节点
      </div>
      <label
        v-for="node in vpns"
        :key="node.id"
        class="flex items-center justify-between gap-3 px-3.5 py-2.5 row-hover cursor-pointer"
      >
        <span class="flex items-center gap-3 min-w-0">
          <input type="checkbox" :value="node.id" v-model="selectedIds" class="w-4 h-4 accent-emerald-600 cursor-pointer shrink-0" />
          <span class="min-w-0">
            <span class="block text-[13px] font-medium text-[var(--ink-primary)] truncate">{{ node.name }}</span>
            <span class="block text-[11px] text-[var(--ink-muted)]">{{ driverLabel(node.driver_type) }}</span>
          </span>
        </span>
        <StatusBadge :variant="statusVariant(node.status)" :label="statusText(node.status)" />
      </label>
    </div>

    <template #footer>
      <button type="button" @click="emit('close')" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
      <button type="button" @click="handleSave" class="btn-primary px-4 py-2 text-xs font-medium cursor-pointer">保存授权</button>
    </template>
  </BaseModal>
</template>
