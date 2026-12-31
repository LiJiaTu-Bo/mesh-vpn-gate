<script setup lang="ts">
import { ref } from 'vue'
import BaseModal from '../BaseModal.vue'

const props = defineProps<{
  open: boolean
  isTauri: boolean
  vergeScript: string
  fullYaml: string
  subscribeUrl: string
  writing: boolean
}>()

const emit = defineEmits<{
  close: []
  import: []
  write: []
  download: [mode: 'verge' | 'yaml']
  notify: [msg: string]
}>()

const tab = ref<'verge' | 'yaml'>('verge')
const copied = ref(false)
const subCopied = ref(false)

function copySub() {
  navigator.clipboard?.writeText(props.subscribeUrl)
  subCopied.value = true
  emit('notify', '已复制订阅链接')
  setTimeout(() => (subCopied.value = false), 2000)
}

function copyContent() {
  const text = tab.value === 'verge' ? props.vergeScript : props.fullYaml
  navigator.clipboard?.writeText(text)
  copied.value = true
  emit('notify', '已复制 Clash 配置')
  setTimeout(() => (copied.value = false), 2000)
}
</script>

<template>
  <BaseModal
    :open="open"
    title="Clash 导入与脚本"
    subtitle="支持一键唤起 Clash 导入订阅，或写入 Clash Verge 全局扩展脚本实现无侵入共存"
    max-width="max-w-3xl"
    @close="emit('close')"
  >
    <div class="space-y-3.5">
      <div class="p-3 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] flex flex-wrap items-center justify-between gap-2.5">
        <div class="min-w-0 flex-1">
          <div class="text-[11px] font-semibold text-[var(--intent-primary-text)]">订阅链接（支持自动更新）</div>
          <div class="text-[11px] font-mono-code text-[var(--ink-secondary)] truncate mt-0.5">{{ subscribeUrl }}</div>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <button @click="copySub" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer bg-[var(--surface-panel)]">
            {{ subCopied ? '已复制' : '复制链接' }}
          </button>
          <button @click="emit('import')" class="btn-brand px-3 py-1 text-xs font-semibold cursor-pointer">
            唤起导入
          </button>
        </div>
      </div>

      <div class="seg-track flex items-center gap-1 text-xs">
        <button
          @click="tab = 'verge'"
          :class="tab === 'verge' ? 'seg-item-active' : 'seg-item'"
          class="flex-1 py-1.5 cursor-pointer"
        >
          Clash Verge 扩展脚本（共存推荐）
        </button>
        <button
          @click="tab = 'yaml'"
          :class="tab === 'yaml' ? 'seg-item-active' : 'seg-item'"
          class="flex-1 py-1.5 cursor-pointer"
        >
          完整 YAML 订阅
        </button>
      </div>

      <div class="terminal-box">
        <div class="px-3.5 py-2 flex items-center justify-between border-b border-[var(--border-terminal)] bg-[var(--surface-terminal-bar)] text-[11px] font-mono-code text-[var(--ink-terminal-muted)]">
          <span class="inline-flex items-center gap-2">
            <span class="inline-flex items-center gap-1" aria-hidden="true">
              <span class="w-2.5 h-2.5 rounded-full bg-rose-500/80"></span>
              <span class="w-2.5 h-2.5 rounded-full bg-amber-400/80"></span>
              <span class="w-2.5 h-2.5 rounded-full bg-emerald-400/80"></span>
            </span>
            <span>{{ tab === 'verge' ? 'meshgate-verge-script.js' : 'meshgate-config.yaml' }}</span>
          </span>
          <span>{{ tab === 'verge' ? 'JavaScript' : 'YAML' }}</span>
        </div>
        <pre class="min-h-[220px] max-h-[340px] p-4 font-mono-code text-[11.5px] leading-[1.7] text-[var(--ink-terminal)] overflow-auto whitespace-pre-wrap select-text">{{ tab === 'verge' ? vergeScript : fullYaml }}</pre>
      </div>
    </div>

    <template #footer>
      <span class="text-[11px] text-[var(--ink-subtle)] mr-auto">
        {{ tab === 'verge' ? '写入后在 Clash Verge 重载配置即可生效' : '也可下载 YAML 文件直接拖入客户端' }}
      </span>
      <div class="flex items-center gap-2 shrink-0">
        <button
          v-if="isTauri && tab === 'verge'"
          @click="emit('write')"
          :disabled="writing"
          class="btn-accent px-3 py-1.5 text-xs font-semibold cursor-pointer disabled:opacity-50"
        >
          {{ writing ? '写入中...' : '一键写入 Verge' }}
        </button>
        <button @click="emit('download', tab)" class="btn-ghost px-3 py-1.5 text-xs cursor-pointer">下载文件</button>
        <button @click="copyContent" class="btn-brand px-3.5 py-1.5 text-xs font-semibold cursor-pointer">
          {{ copied ? '已复制' : '复制内容' }}
        </button>
      </div>
    </template>
  </BaseModal>
</template>
