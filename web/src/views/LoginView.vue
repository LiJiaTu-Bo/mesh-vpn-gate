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

const savedUser = localStorage.getItem('meshgate_web_last_user') || ''
const form = reactive({ username: savedUser, password: '' })
const rememberMe = ref(true)
const showPassword = ref(false)
const showForgotTip = ref(false)
const submitting = ref(false)
const error = ref('')

async function submit(fn: (u: string, p: string) => Promise<void>) {
  error.value = ''
  submitting.value = true
  try {
    await fn(form.username.trim(), form.password)
    if (rememberMe.value) {
      localStorage.setItem('meshgate_web_last_user', form.username.trim())
    } else {
      localStorage.removeItem('meshgate_web_last_user')
    }
  } catch (err: any) {
    error.value = err.message || '登录失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen grid grid-cols-1 lg:grid-cols-12 bg-[var(--surface-canvas)] relative">
    <!-- 右上角主题切换 -->
    <button
      @click="emit('toggle-theme')"
      :aria-label="theme === 'dark' ? '切换浅色模式' : '切换深色模式'"
      class="btn-ghost fixed top-5 right-5 z-20 w-9 h-9 flex items-center justify-center cursor-pointer bg-[var(--surface-panel)]/90 backdrop-blur"
    >
      <svg v-if="theme === 'dark'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <circle cx="12" cy="12" r="4" />
        <path stroke-linecap="round" d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
      </svg>
      <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
      </svg>
    </button>

    <!-- 左侧品牌与 Mesh 拓扑区（桌面 7/12） -->
    <section
      :class="
        theme === 'dark'
          ? 'bg-[#0A0F1C] border-r border-white/5'
          : 'bg-gradient-to-br from-[#EEF4FF] via-[#F4F7FC] to-[#E8F1FF] border-r border-[var(--border-subtle)]'
      "
      class="hidden lg:flex lg:col-span-7 relative overflow-hidden flex-col justify-between p-12 xl:p-16"
    >
      <!-- 背景 Mesh SVG 网格 -->
      <svg
        class="absolute inset-0 w-full h-full pointer-events-none opacity-65"
        viewBox="0 0 800 640"
        preserveAspectRatio="xMidYMid slice"
        aria-hidden="true"
      >
        <defs>
          <radialGradient id="mesh-glow" cx="50%" cy="46%" r="48%">
            <stop offset="0%" :stop-color="theme === 'dark' ? '#3B82F6' : '#60A5FA'" :stop-opacity="theme === 'dark' ? 0.24 : 0.22" />
            <stop offset="100%" :stop-color="theme === 'dark' ? '#0A0F1C' : '#EEF4FF'" stop-opacity="0" />
          </radialGradient>
        </defs>
        <rect width="800" height="640" fill="url(#mesh-glow)" />
        <g :stroke="theme === 'dark' ? 'rgba(96,165,250,0.18)' : 'rgba(37,99,235,0.14)'" stroke-width="1">
          <path d="M90 120 L260 200 L420 130 L610 190 L720 110" fill="none" />
          <path d="M60 320 L240 280 L400 320 L580 270 L740 350" fill="none" />
          <path d="M120 510 L290 430 L470 490 L660 440" fill="none" />
          <path d="M260 200 L240 280 L290 430" fill="none" />
          <path d="M420 130 L400 320 L470 490" fill="none" />
          <path d="M610 190 L580 270 L660 440" fill="none" />
          <path d="M260 200 L400 320 L610 190" fill="none" stroke-dasharray="4 6" class="flow-dash" />
        </g>
        <g :fill="theme === 'dark' ? '#38BDF8' : '#2563EB'" :opacity="theme === 'dark' ? 0.65 : 0.4">
          <circle cx="90" cy="120" r="3" />
          <circle cx="260" cy="200" r="4.5" />
          <circle cx="420" cy="130" r="3.5" />
          <circle cx="610" cy="190" r="4.5" />
          <circle cx="720" cy="110" r="3" />
          <circle cx="240" cy="280" r="4" />
          <circle cx="400" cy="320" r="6" />
          <circle cx="580" cy="270" r="4" />
          <circle cx="290" cy="430" r="3.5" />
          <circle cx="470" cy="490" r="4" />
          <circle cx="660" cy="440" r="3.5" />
        </g>
      </svg>

      <!-- 顶部标识与状态 -->
      <div class="relative z-10 flex items-center justify-between">
        <div class="flex items-center gap-3">
          <BrandLogo :size="36" />
          <div>
            <div class="font-mono-code font-semibold text-base tracking-tight text-[var(--ink-primary)]">MeshGate</div>
            <div class="text-[11px] font-mono-code text-[var(--ink-subtle)]">MULTI-PROJECT VPN CONTROL PLANE</div>
          </div>
        </div>
        <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full border border-[var(--border-default)] bg-[var(--surface-panel)]/70 backdrop-blur text-[11px] font-mono-code">
          <span
            :class="healthStatus === 'ok' ? 'status-dot-live' : healthStatus === 'error' ? 'bg-[var(--intent-danger)]' : 'bg-[var(--ink-subtle)]'"
            class="w-2 h-2 rounded-full"
          ></span>
          <span class="text-[var(--ink-secondary)]">
            {{ healthStatus === 'ok' ? 'Gateway API 在线' : healthStatus === 'error' ? 'Gateway API 异常' : '检测网关中' }}
          </span>
        </div>
      </div>

      <!-- 中部主标题 -->
      <div class="relative z-10 max-w-xl space-y-5">
        <div class="inline-flex items-center gap-2 px-2.5 py-1 rounded-md bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] text-[11px] font-mono-code font-semibold">
          <span>SINGLE-PORT GATEWAY · :10800</span>
        </div>
        <h1 class="text-[28px] xl:text-[32px] font-bold leading-[1.28] tracking-tight text-[var(--ink-primary)]">
          一次登录，按权限分发，<br />多项目并发分流
        </h1>
        <p class="text-[14px] leading-relaxed text-[var(--ink-muted)]">
          MeshGate 多项目 VPN 统一管控平台 —— 集中纳管 OpenVPN、WireGuard、OpenConnect、FortiVPN 与外置 Agent 隧道，通过单端口鉴权网关实现安全可审计的内网访问。
        </p>
      </div>

      <!-- 底部三特性 -->
      <div class="relative z-10 grid grid-cols-3 gap-4 pt-6 border-t border-[var(--border-subtle)]">
        <div class="flex items-start gap-2.5">
          <span class="w-8 h-8 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] flex items-center justify-center shrink-0">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <circle cx="12" cy="5" r="2.5" />
              <circle cx="5" cy="18" r="2.5" />
              <circle cx="19" cy="18" r="2.5" />
              <path stroke-linecap="round" d="M10.8 7.2L6.2 15.8M13.2 7.2L17.8 15.8M7.5 18h9" />
            </svg>
          </span>
          <div>
            <div class="text-xs font-semibold text-[var(--ink-primary)]">多协议统一纳管</div>
            <div class="text-[11px] text-[var(--ink-subtle)] mt-0.5">容器与外置 Agent</div>
          </div>
        </div>

        <div class="flex items-start gap-2.5">
          <span class="w-8 h-8 rounded-lg bg-[var(--intent-info-cyan-soft)] border border-[var(--intent-info-cyan-border)] text-[var(--intent-info-cyan)] flex items-center justify-center shrink-0">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linejoin="round" d="M12 3l7 3v5c0 4.5-3 7.8-7 9.5C8 18.8 5 15.5 5 11V6l7-3z" />
              <path stroke-linecap="round" stroke-linejoin="round" d="M9.5 12l1.8 1.8 3.5-3.8" />
            </svg>
          </span>
          <div>
            <div class="text-xs font-semibold text-[var(--ink-primary)]">单端口鉴权网关</div>
            <div class="text-[11px] text-[var(--ink-subtle)] mt-0.5">HTTP / SOCKS5</div>
          </div>
        </div>

        <div class="flex items-start gap-2.5">
          <span class="w-8 h-8 rounded-lg bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[var(--intent-success-text)] flex items-center justify-center shrink-0">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
            </svg>
          </span>
          <div>
            <div class="text-xs font-semibold text-[var(--ink-primary)]">RBAC 即时踢线</div>
            <div class="text-[11px] text-[var(--ink-subtle)] mt-0.5">撤销权限毫秒断开</div>
          </div>
        </div>
      </div>
    </section>

    <!-- 右侧登录表单区（桌面 5/12） -->
    <section class="lg:col-span-5 flex items-center justify-center p-6 sm:p-10 ops-grid-bg">
      <div class="w-full max-w-[400px] panel p-7 sm:p-8 space-y-6">
        <div class="flex items-center gap-3 lg:hidden pb-4 border-b border-[var(--border-subtle)]">
          <BrandLogo :size="32" />
          <div>
            <div class="font-mono-code font-semibold text-sm text-[var(--ink-primary)]">MeshGate</div>
            <div class="text-[11px] text-[var(--ink-subtle)]">多项目 VPN 统一管控平台</div>
          </div>
        </div>

        <div class="space-y-1">
          <h2 class="text-[20px] font-bold text-[var(--ink-primary)] tracking-tight">欢迎回来</h2>
          <p class="text-xs text-[var(--ink-muted)]">登录 MeshGate 管理控制台以运维节点与授权</p>
        </div>

        <div
          v-if="error"
          role="alert"
          class="px-3 py-2.5 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs"
        >
          {{ error }}
        </div>

        <form @submit.prevent="submit(onSubmitLogin)" class="space-y-4">
          <div>
            <label for="web-login-user" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1.5">用户名</label>
            <div class="relative">
              <svg class="w-4 h-4 text-[var(--ink-subtle)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M16 19v-1a4 4 0 00-4-4H8a4 4 0 00-4 4v1" />
                <circle cx="10" cy="7.5" r="3" />
              </svg>
              <input
                id="web-login-user"
                v-model="form.username"
                required
                autocomplete="username"
                placeholder="admin"
                class="field-control w-full h-[42px] pl-9 pr-3 text-[13px]"
              />
            </div>
          </div>

          <div>
            <label for="web-login-pass" class="block text-xs font-medium text-[var(--ink-secondary)] mb-1.5">密码</label>
            <div class="relative">
              <svg class="w-4 h-4 text-[var(--ink-subtle)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <rect x="5" y="11" width="14" height="9" rx="2" />
                <path stroke-linecap="round" d="M8 11V8a4 4 0 018 0v3" />
              </svg>
              <input
                id="web-login-pass"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                required
                autocomplete="current-password"
                placeholder="请输入管理员密码"
                class="field-control w-full h-[42px] pl-9 pr-14 text-[13px]"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                class="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] font-medium text-[var(--ink-muted)] hover:text-[var(--ink-primary)] cursor-pointer"
              >
                {{ showPassword ? '隐藏' : '显示' }}
              </button>
            </div>
          </div>

          <div class="flex items-center justify-between text-xs pt-0.5">
            <label class="inline-flex items-center gap-2 text-[var(--ink-secondary)] cursor-pointer select-none">
              <input
                v-model="rememberMe"
                type="checkbox"
                class="w-4 h-4 rounded accent-[var(--intent-primary)] cursor-pointer"
              />
              <span>记住我</span>
            </label>
            <button
              type="button"
              @click="showForgotTip = !showForgotTip"
              class="text-[var(--intent-primary-text)] hover:underline cursor-pointer"
            >
              忘记密码？
            </button>
          </div>

          <div
            v-if="showForgotTip"
            class="px-3 py-2 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] text-[var(--intent-primary-text)] text-[11px]"
          >
            请联系系统管理员或通过服务端 CLI 重置管理员口令。
          </div>

          <button
            type="submit"
            :disabled="submitting"
            class="btn-brand w-full h-[46px] text-[13.5px] font-semibold cursor-pointer disabled:opacity-50 flex items-center justify-center gap-2"
          >
            <svg v-if="submitting" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2.5" class="opacity-25" />
              <path d="M21 12a9 9 0 00-9-9" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" />
            </svg>
            <span>{{ submitting ? '正在验证...' : '登录控制台' }}</span>
          </button>
        </form>

        <div class="px-3 py-2.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] flex items-start gap-2 text-[11px] text-[var(--ink-muted)]">
          <svg class="w-3.5 h-3.5 shrink-0 mt-0.5 text-[var(--intent-primary-text)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
            <circle cx="12" cy="12" r="9" />
            <path stroke-linecap="round" d="M12 11v5M12 8h.01" />
          </svg>
          <div class="space-y-0.5">
            <div class="font-mono-code text-[var(--ink-secondary)]">默认管理员 admin / Admin@123456</div>
            <div class="text-[10.5px] text-[var(--ink-subtle)]">仅用于首次初始化，登录后请立即修改密码</div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
