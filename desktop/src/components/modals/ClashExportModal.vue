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
    max-width="max-w-2xl"
    @close="emit('close')"
  >
    <div class="p-3 rounded-lg bg-[var(--intent-primary-soft)] border border-[var(--intent-primary-border)] flex flex-wrap items-center justify-between gap-2.5">
      <div class="min-w-0 flex-1">
        <div class="text-[11px] font-semibold text-[var(--intent-primary-text)]">订阅链接（支持自动更新）</div>
        <div class="text-[11px] font-mono-code text-[var(--ink-muted)] truncate mt-0.5">{{ subscribeUrl }}</div>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <button @click="copySub" class="btn-ghost px-2.5 py-1 text-xs cursor-pointer bg-[var(--surface-panel)]">
          {{ subCopied ? '已复制' : '复制链接' }}
        </button>
        <button @click="emit('import')" class="btn-primary px-3 py-1 text-xs font-medium cursor-pointer">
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
        Clash Verge 扩展脚本 (共存推荐)
      </button>
      <button
        @click="tab = 'yaml'"
        :class="tab === 'yaml' ? 'seg-item-active' : 'seg-item'"
        class="flex-1 py-1.5 cursor-pointer"
      >
        完整 YAML 订阅
      </button>
    </div>

    <pre class="flex-1 min-h-[200px] p-3.5 rounded-lg bg-[var(--surface-subtle)] border border-[var(--border-subtle)] font-mono-code text-[11px] text-[var(--ink-secondary)] overflow-auto whitespace-pre-wrap select-text leading-relaxed">{{ tab === 'verge' ? vergeScript : fullYaml }}</pre>

    <template #footer>
      <span class="text-[11px] text-[var(--ink-subtle)]">
        {{ tab === 'verge' ? '写入后在 Clash Verge 重载配置即可生效' : '也可下载 YAML 文件直接拖入客户端' }}
      </span>
      <div class="flex items-center gap-2 shrink-0">
        <button
          v-if="isTauri && tab === 'verge'"
          @click="emit('write')"
          :disabled="writing"
          class="btn-accent px-3 py-1.5 text-xs font-medium cursor-pointer disabled:opacity-50"
        >
          {{ writing ? '写入中...' : '一键写入 Verge' }}
        </button>
        <button @click="emit('download', tab)" class="btn-ghost px-3 py-1.5 text-xs cursor-pointer">下载文件</button>
        <button @click="copyContent" class="btn-primary px-3.5 py-1.5 text-xs font-medium cursor-pointer">
          {{ copied ? '已复制' : '复制内容' }}
        </button>
      </div>
    </template>
  </BaseModal>
</template>
