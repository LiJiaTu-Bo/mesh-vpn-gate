<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import BrandLogo from '../components/BrandLogo.vue'
import type { SavedGateway, ThemeMode } from '../types'

const props = defineProps<{
  theme: ThemeMode
  defaultServerUrl: string
  savedGateways: SavedGateway[]
  busy: boolean
  onSubmitLogin: (serverUrl: string, username: string, password: string) => Promise<void>
}>()

const emit = defineEmits<{ 'toggle-theme': [] }>()

const form = reactive({
  serverUrl: props.defaultServerUrl,
  username: '',
  password: '',
})
const showPassword = ref(false)
const error = ref('')

watch(
  () => props.defaultServerUrl,
  (url) => {
    form.serverUrl = url
  }
)

async function submit() {
  error.value = ''
  try {
    await props.onSubmitLogin(form.serverUrl, form.username, form.password)
  } catch (err: any) {
    error.value = err.message || '登录失败'
  }
}
</script>

<template>
  <div class="min-h-screen ops-grid-bg flex items-center justify-center p-6 relative">
    <button
      @click="emit('toggle-theme')"
      class="btn-ghost fixed top-5 right-5 px-3 py-1.5 text-xs cursor-pointer bg-[var(--surface-panel)]"
    >
      {{ theme === 'light' ? '深色' : '浅色' }}
    </button>

    <div class="w-full max-w-[380px] panel p-7 space-y-5">
      <div class="flex items-center gap-3 pb-4 border-b border-[var(--border-subtle)]">
        <BrandLogo :size="36" />
        <div class="min-w-0">
          <h1 class="font-mono-code font-semibold text-base tracking-tight text-[var(--ink-primary)]">MeshGate</h1>
          <p class="text-xs text-[var(--ink-muted)]">轻量化桌面客户端</p>
        </div>
      </div>

      <div
        v-if="error"
        role="alert"
        class="px-3 py-2 rounded-md bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs"
      >
        {{ error }}
      </div>

      <form @submit.prevent="submit" class="space-y-3.5">
        <div class="space-y-1.5">
          <label for="dt-server" class="block text-xs font-medium text-[var(--ink-secondary)]">网关地址</label>
          <input
            id="dt-server"
            v-model="form.serverUrl"
            required
            placeholder="http://127.0.0.1:8080"
            class="field-control w-full px-3 py-2 text-xs font-mono-code"
          />
          <div v-if="savedGateways.length > 0" class="flex flex-wrap gap-1 pt-0.5">
            <button
              v-for="gw in savedGateways"
              :key="gw.url"
              type="button"
              @click="form.serverUrl = gw.url"
              class="px-2 py-0.5 rounded bg-[var(--surface-subtle)] border border-[var(--border-subtle)] hover:border-[var(--intent-primary-border)] text-[10.5px] font-mono-code text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
            >
              {{ gw.url.replace(/^https?:\/\//, '') }}
            </button>
          </div>
        </div>

        <div>
          <label for="dt-user" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1">账号</label>
          <input
            id="dt-user"
            v-model="form.username"
            required
            autocomplete="username"
            placeholder="请输入账号"
            class="field-control w-full px-3 py-2 text-xs"
          />
        </div>

        <div>
          <label for="dt-pass" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1">密码</label>
          <div class="relative">
            <input
              id="dt-pass"
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              required
              autocomplete="current-password"
              placeholder="请输入密码"
              class="field-control w-full pl-3 pr-10 py-2 text-xs"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[11px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
            >
              {{ showPassword ? '隐藏' : '显示' }}
            </button>
          </div>
        </div>

        <button
          type="submit"
          :disabled="busy"
          class="btn-primary w-full py-2 text-xs font-medium cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '正在连接...' : '登录并同步' }}
        </button>
      </form>
    </div>
  </div>
</template>
