<script setup lang="ts">
import { reactive, ref } from 'vue'
import BaseModal from '../BaseModal.vue'
import type { CreateUserPayload } from '../../types'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  close: []
  submit: [payload: CreateUserPayload]
}>()

const showPassword = ref(false)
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
  showPassword.value = false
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
        <input v-model="form.username" placeholder="例如：zhangsan" class="field-control w-full px-3 py-2 text-[13px] font-mono-code" />
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">显示姓名</label>
        <input v-model="form.display_name" placeholder="例如：张三" class="field-control w-full px-3 py-2 text-[13px]" />
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">初始密码（至少 6 位）*</label>
        <div class="relative">
          <input
            v-model="form.password"
            :type="showPassword ? 'text' : 'password'"
            placeholder="请输入初始密码"
            class="field-control w-full pl-3 pr-12 py-2 text-[13px]"
          />
          <button
            type="button"
            @click="showPassword = !showPassword"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
          >
            {{ showPassword ? '隐藏' : '显示' }}
          </button>
        </div>
      </div>
      <div>
        <label class="block text-[var(--ink-muted)] mb-1">角色</label>
        <select v-model="form.role" class="field-control w-full px-3 py-2 text-[13px] cursor-pointer">
          <option value="user">普通成员</option>
          <option value="admin">管理员</option>
        </select>
        <p
          v-if="form.role === 'admin'"
          class="mt-2 px-3 py-2 rounded-lg bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-[var(--intent-warning-text)] text-[11px]"
        >
          管理员拥有全部 VPN 节点访问权及控制台管理权限，请谨慎授予。
        </p>
      </div>
    </div>

    <template #footer>
      <button type="button" @click="emit('close')" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
      <button type="button" @click="handleSubmit" class="btn-brand px-4 py-2 text-xs font-semibold cursor-pointer">创建成员</button>
    </template>
  </BaseModal>
</template>
