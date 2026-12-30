<script setup lang="ts">
import { reactive } from 'vue'
import BaseModal from '../BaseModal.vue'
import type { CreateUserPayload } from '../../types'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  close: []
  submit: [payload: CreateUserPayload]
}>()

const form = reactive({
  username: '',
  display_name: '',
  password: '',
  role: 'user',
})

function handleSubmit() {
  emit('submit', { ...form })
  form.username = ''
  form.display_name = ''
  form.password = ''
  form.role = 'user'
}
</script>

<template>
  <BaseModal
    :open="props.open"
    title="新增成员"
    subtitle="创建后可在成员列表分配可访问的 VPN 节点"
    max-width="max-w-md"
    @close="emit('close')"
  >
    <div class="space-y-3.5 text-xs">
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">用户名 *</label>
        <input v-model="form.username" placeholder="例如：zhangsan" class="field-control w-full px-3 py-2 text-[13px]" />
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">显示姓名</label>
        <input v-model="form.display_name" placeholder="例如：张三" class="field-control w-full px-3 py-2 text-[13px]" />
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">初始密码（至少 6 位）*</label>
        <input v-model="form.password" type="password" class="field-control w-full px-3 py-2 text-[13px]" />
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">角色</label>
        <select v-model="form.role" class="field-control w-full px-3 py-2 text-[13px] cursor-pointer">
          <option value="user">普通成员</option>
          <option value="admin">管理员</option>
        </select>
      </div>
    </div>

    <template #footer>
      <button type="button" @click="emit('close')" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
      <button type="button" @click="handleSubmit" class="btn-primary px-4 py-2 text-xs font-medium cursor-pointer">创建成员</button>
    </template>
  </BaseModal>
</template>
