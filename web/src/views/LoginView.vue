<script setup lang="ts">
import { reactive, ref } from 'vue'
import BrandLogo from '../components/BrandLogo.vue'
import type { ThemeMode } from '../types'

defineProps<{
  theme: ThemeMode
  healthStatus: 'checking' | 'ok' | 'error'
  onSubmitLogin: (username: string, password: string) => Promise<void>
}>()

const emit = defineEmits<{ 'toggle-theme': [] }>()

const form = reactive({ username: 'admin', password: '' })
const showPassword = ref(false)
const submitting = ref(false)
const error = ref('')

async function submit(fn: (u: string, p: string) => Promise<void>) {
  error.value = ''
  submitting.value = true
  try {
    await fn(form.username, form.password)
  } catch (err: any) {
    error.value = err.message || '登录失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen ops-grid-bg flex flex-col items-center justify-center p-6 relative">
    <button
      @click="emit('toggle-theme')"
      :aria-label="theme === 'dark' ? '切换浅色模式' : '切换深色模式'"
      class="btn-ghost fixed top-5 right-5 px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer bg-[var(--surface-panel)]"
    >
      <span>{{ theme === 'dark' ? '浅色' : '深色' }}</span>
    </button>

    <div class="w-full max-w-[380px] panel p-7 space-y-6">
      <div class="flex items-center gap-3 pb-5 border-b border-[var(--border-subtle)]">
        <BrandLogo :size="36" />
        <div class="min-w-0">
          <h1 class="font-mono-code font-semibold text-base tracking-tight text-[var(--ink-primary)]">MeshGate</h1>
          <p class="text-xs text-[var(--ink-muted)]">多项目 VPN 运维控制台</p>
        </div>
      </div>

      <div
        v-if="error"
        role="alert"
        class="px-3 py-2 rounded-md bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs"
      >
        {{ error }}
      </div>

      <form @submit.prevent="submit(onSubmitLogin)" class="space-y-4">
        <div>
          <label for="web-login-user" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1.5">管理员账号</label>
          <input
            id="web-login-user"
            v-model="form.username"
            required
            autocomplete="username"
            placeholder="admin"
            class="field-control w-full px-3 py-2 text-[13px]"
          />
        </div>

        <div>
          <label for="web-login-pass" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1.5">密码</label>
          <div class="relative">
            <input
              id="web-login-pass"
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              required
              autocomplete="current-password"
              placeholder="请输入管理员密码"
              class="field-control w-full pl-3 pr-10 py-2 text-[13px]"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[11px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
            >
              {{ showPassword ? '隐藏' : '显示' }}
            </button>
          </div>
        </div>

        <button
          type="submit"
          :disabled="submitting"
          class="btn-primary w-full py-2 text-[13px] font-medium cursor-pointer disabled:opacity-50"
        >
          {{ submitting ? '正在验证...' : '登录控制台' }}
        </button>
      </form>

      <div class="pt-4 border-t border-[var(--border-subtle)] flex items-center justify-between text-[11px] text-[var(--ink-subtle)]">
        <span class="inline-flex items-center gap-1.5">
          <span
            :class="healthStatus === 'ok' ? 'bg-[var(--intent-success)]' : healthStatus === 'error' ? 'bg-[var(--intent-danger)]' : 'bg-[var(--ink-subtle)]'"
            class="w-1.5 h-1.5 rounded-full"
          ></span>
          <span>{{ healthStatus === 'ok' ? '网关 API 正常在线' : healthStatus === 'error' ? '网关 API 连接异常' : '正在检测网关...' }}</span>
        </span>
        <span class="font-mono-code">:8080</span>
      </div>
    </div>
  </div>
</template>
