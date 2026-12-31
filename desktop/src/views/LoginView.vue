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

const emit = defineEmits<{
  'toggle-theme': []
  'open-guide': []
}>()

const form = reactive({
  serverUrl: props.defaultServerUrl,
  username: '',
  password: '',
})
const rememberMe = ref(true)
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
      :aria-label="theme === 'dark' ? '切换浅色模式' : '切换深色模式'"
      class="btn-ghost fixed top-5 right-5 w-9 h-9 flex items-center justify-center cursor-pointer bg-[var(--surface-panel)]"
    >
      <svg v-if="theme === 'dark'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <circle cx="12" cy="12" r="4" />
        <path stroke-linecap="round" d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
      </svg>
      <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
      </svg>
    </button>

    <div class="w-full max-w-[440px] panel p-7 sm:p-8 space-y-5">
      <div class="flex flex-col items-center text-center gap-2.5 pb-4 border-b border-[var(--border-subtle)]">
        <BrandLogo :size="44" />
        <div>
          <h1 class="font-mono-code font-bold text-[19px] tracking-tight text-[var(--ink-primary)]">MeshGate</h1>
          <p class="text-xs text-[var(--ink-muted)] mt-0.5">轻量化桌面客户端</p>
        </div>
      </div>

      <div
        v-if="error"
        role="alert"
        class="px-3 py-2.5 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs"
      >
        {{ error }}
      </div>

      <form @submit.prevent="submit" class="space-y-4">
        <div class="space-y-1.5">
          <label for="dt-server" class="block text-xs font-medium text-[var(--ink-secondary)]">网关地址</label>
          <input
            id="dt-server"
            v-model="form.serverUrl"
            required
            placeholder="http://127.0.0.1:8080"
            class="field-control w-full h-[40px] px-3 text-xs font-mono-code"
          />
          <div v-if="savedGateways.length > 0" class="flex flex-wrap gap-1.5 pt-1">
            <button
              v-for="gw in savedGateways"
              :key="gw.url"
              type="button"
              @click="form.serverUrl = gw.url"
              :class="
                form.serverUrl === gw.url
                  ? 'bg-[var(--intent-primary-soft)] border-[var(--intent-primary-border)] text-[var(--intent-primary-text)]'
                  : 'bg-[var(--surface-subtle)] border-[var(--border-subtle)] text-[var(--ink-muted)] hover:text-[var(--ink-primary)]'
              "
              class="px-2 py-0.5 rounded-md border text-[10.5px] font-mono-code cursor-pointer transition-colors"
            >
              {{ gw.url.replace(/^https?:\/\//, '') }}
            </button>
          </div>
        </div>

        <div>
          <label for="dt-user" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1">用户名</label>
          <input
            id="dt-user"
            v-model="form.username"
            required
            autocomplete="username"
            placeholder="请输入账号"
            class="field-control w-full h-[40px] px-3 text-[13px]"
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
              class="field-control w-full h-[40px] pl-3 pr-14 text-[13px]"
            />
            <button
              type="button"
              @click="showPassword = !showPassword"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] font-medium text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
            >
              {{ showPassword ? '隐藏' : '显示' }}
            </button>
          </div>
        </div>

        <div class="flex items-center justify-between text-xs pt-0.5">
          <label class="inline-flex items-center gap-2 text-[var(--ink-secondary)] cursor-pointer select-none">
            <input v-model="rememberMe" type="checkbox" class="w-4 h-4 rounded accent-[var(--intent-primary)] cursor-pointer" />
            <span>记住网关与账号</span>
          </label>
          <button
            type="button"
            @click="emit('open-guide')"
            class="text-[var(--intent-primary-text)] hover:underline cursor-pointer"
          >
            接入指南
          </button>
        </div>

        <button
          type="submit"
          :disabled="busy"
          class="btn-brand w-full h-[44px] text-[13.5px] font-semibold cursor-pointer disabled:opacity-50"
        >
          {{ busy ? '正在连接...' : '登录并连接' }}
        </button>
      </form>

      <div class="pt-3.5 border-t border-[var(--border-subtle)] flex items-center justify-center gap-1.5 text-[11px] font-mono-code text-[var(--ink-subtle)]">
        <svg class="w-3.5 h-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
          <rect x="5" y="11" width="14" height="9" rx="2" />
          <path stroke-linecap="round" d="M8 11V8a4 4 0 018 0v3" />
        </svg>
        <span>凭据经 AES-256-GCM 加密存储</span>
      </div>
    </div>
  </div>
</template>
