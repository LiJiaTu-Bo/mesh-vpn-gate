<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import GatewaySidebar from './components/GatewaySidebar.vue'
import TopologyHeader from './components/TopologyHeader.vue'
import NodeDetailModal from './components/modals/NodeDetailModal.vue'
import ClashExportModal from './components/modals/ClashExportModal.vue'
import GuideModal from './components/modals/GuideModal.vue'
import LoginView from './views/LoginView.vue'
import OverviewView from './views/OverviewView.vue'
import AccessView from './views/AccessView.vue'
import { useTheme } from './composables/useTheme'
import { useToast } from './composables/useToast'
import { useDesktopClient } from './composables/useDesktopClient'
import { formatDuration } from './utils/format'
import type { DesktopView, VPNNode } from './types'

const { theme, toggleTheme, initTheme } = useTheme()
const { toastMsg, errorMsg, notify, setError, clearError } = useToast()
const client = useDesktopClient({ notify, setError, clearError })

const activeView = ref<DesktopView>('overview')
const detailNode = ref<VPNNode | null>(null)
const showGuideModal = ref(false)
const uptimeSec = ref(0)
let timer: number | null = null

watch(
  () => client.connected.value,
  (isConnected) => {
    if (isConnected) {
      uptimeSec.value = 0
      if (timer) window.clearInterval(timer)
      timer = window.setInterval(() => {
        uptimeSec.value += 1
      }, 1000)
    } else {
      if (timer) {
        window.clearInterval(timer)
        timer = null
      }
      uptimeSec.value = 0
    }
  }
)

function handleExportFromDetail(nodeId: number) {
  detailNode.value = null
  client.openClashExport(nodeId)
}

onMounted(async () => {
  initTheme()
  await client.restore()
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <template v-if="!client.session.value">
    <LoginView
      :theme="theme"
      :default-server-url="client.defaultServerUrl.value"
      :saved-gateways="client.savedGateways.value"
      :busy="client.busy.value"
      :on-submit-login="client.login"
      @toggle-theme="toggleTheme"
      @open-guide="showGuideModal = true"
    />
    <GuideModal :open="showGuideModal" @close="showGuideModal = false" />
  </template>

  <div v-else class="h-screen flex bg-[var(--surface-canvas)] overflow-hidden">
    <GatewaySidebar
      v-model:active-view="activeView"
      :session="client.session.value"
      :connected="client.connected.value"
      :selected-count="client.selectedNodeIds.value.length"
      :online-count="client.onlineCount.value"
      :vpn-count="client.vpns.value.length"
      @open-export="() => client.openClashExport()"
      @open-guide="showGuideModal = true"
      @logout="client.logout"
    />

    <main class="flex-1 min-w-0 flex flex-col h-screen overflow-hidden">
      <TopologyHeader
        :active-view="activeView"
        :session="client.session.value"
        :server-host="client.serverHost.value"
        :saved-gateways="client.savedGateways.value"
        :theme="theme"
        :connected="client.connected.value"
        :online-count="client.onlineCount.value"
        :total-count="client.vpns.value.length"
        @switch-gateway="client.switchGateway"
        @refresh="() => client.loadMyVPNs(true)"
        @toggle-theme="toggleTheme"
        @logout="client.logout"
      />

      <div class="flex-1 p-5 space-y-4 overflow-y-auto">
        <div
          v-if="toastMsg"
          role="status"
          class="px-3.5 py-2 rounded-lg bg-[var(--intent-success-soft)] border border-[var(--intent-success-border)] text-[var(--intent-success-text)] text-xs font-medium"
        >
          {{ toastMsg }}
        </div>
        <div
          v-if="errorMsg"
          role="alert"
          class="px-3.5 py-2 rounded-lg bg-[var(--intent-danger-soft)] border border-[var(--intent-danger-border)] text-[var(--intent-danger-text)] text-xs flex items-center justify-between gap-2"
        >
          <span>{{ errorMsg }}</span>
          <button @click="clearError" class="underline shrink-0 cursor-pointer">关闭</button>
        </div>

        <OverviewView
          v-if="activeView === 'overview'"
          v-model:tunnel-mode="client.tunnelMode.value"
          :vpns="client.vpns.value"
          :connected="client.connected.value"
          :busy="client.busy.value"
          :access-method="client.accessMethod.value"
          :local-port="client.localPort.value"
          :selected-count="client.selectedNodeIds.value.length"
          :online-count="client.onlineCount.value"
          @toggle-connect="client.toggleConnect"
          @open-access="activeView = 'access'"
          @select="(n) => (detailNode = n)"
          @notify="notify"
        />

        <AccessView
          v-else
          v-model:access-method="client.accessMethod.value"
          v-model:tunnel-mode="client.tunnelMode.value"
          :vpns="client.vpns.value"
          :selected-node-ids="client.selectedNodeIds.value"
          :local-port="client.localPort.value"
          :connected="client.connected.value"
          :busy="client.busy.value"
          @toggle-node="client.toggleNodeSelection"
          @select-all-online="client.selectAllOnline"
          @clear-selection="client.clearSelection"
          @toggle-connect="client.toggleConnect"
          @open-clash-export="client.openClashExport"
          @import-clash="client.importToClash"
          @select-detail="(n) => (detailNode = n)"
          @open-guide="showGuideModal = true"
          @notify="notify"
        />
      </div>

      <!-- 底部 28px 状态栏 -->
      <footer class="h-[28px] shrink-0 px-4 border-t border-[var(--border-subtle)] bg-[var(--surface-panel)] flex items-center justify-between gap-3 text-[11px] font-mono-code text-[var(--ink-subtle)]">
        <div class="flex items-center gap-3 min-w-0 truncate">
          <span class="inline-flex items-center gap-1.5">
            <span
              :class="client.connected.value ? 'bg-[var(--intent-success)]' : 'bg-[var(--ink-subtle)]'"
              class="w-1.5 h-1.5 rounded-full"
            ></span>
            <span>{{ client.accessMethod.value === 'clash' ? 'Clash 共存模式' : `sing-box · ${client.tunnelMode.value.toUpperCase()}` }}</span>
          </span>
          <span v-if="client.connected.value">运行时长 {{ formatDuration(uptimeSec) }}</span>
        </div>
        <div class="flex items-center gap-3 shrink-0">
          <span>127.0.0.1:{{ client.localPort.value }}</span>
          <span class="hidden sm:inline">{{ client.serverHost.value }}:10800</span>
        </div>
      </footer>
    </main>

    <NodeDetailModal
      :node="detailNode"
      @close="detailNode = null"
      @export="handleExportFromDetail"
    />

    <ClashExportModal
      :open="client.showClashModal.value"
      :is-tauri="client.isTauri.value"
      :verge-script="client.clashVergeScript.value"
      :full-yaml="client.clashFullYaml.value || client.clashYamlSnippet.value"
      :subscribe-url="client.clashSubscribeUrl.value || client.buildSubscribeUrl()"
      :writing="client.clashWriting.value"
      @close="client.showClashModal.value = false"
      @import="() => client.importToClash()"
      @write="client.writeClashVergeScript"
      @download="client.downloadClashFile"
      @notify="notify"
    />

    <GuideModal :open="showGuideModal" @close="showGuideModal = false" />
  </div>
</template>
