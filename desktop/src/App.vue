<script setup lang="ts">
import { onMounted, ref } from 'vue'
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
import type { DesktopView, VPNNode } from './types'

const { theme, toggleTheme, initTheme } = useTheme()
const { toastMsg, errorMsg, notify, setError, clearError } = useToast()
const client = useDesktopClient({ notify, setError, clearError })

const activeView = ref<DesktopView>('access')
const detailNode = ref<VPNNode | null>(null)
const showGuideModal = ref(false)

function handleExportFromDetail(nodeId: number) {
  detailNode.value = null
  client.openClashExport(nodeId)
}

onMounted(async () => {
  initTheme()
  await client.restore()
})
</script>

<template>
  <LoginView
    v-if="!client.session.value"
    :theme="theme"
    :default-server-url="client.defaultServerUrl.value"
    :saved-gateways="client.savedGateways.value"
    :busy="client.busy.value"
    :on-submit-login="client.login"
    @toggle-theme="toggleTheme"
  />

  <div v-else class="min-h-screen flex bg-[var(--surface-canvas)]">
    <GatewaySidebar
      v-model:active-view="activeView"
      :session="client.session.value"
      :saved-gateways="client.savedGateways.value"
      :access-method="client.accessMethod.value"
      :tunnel-mode="client.tunnelMode.value"
      :local-port="client.localPort.value"
      :connected="client.connected.value"
      :busy="client.busy.value"
      :selected-count="client.selectedNodeIds.value.length"
      :online-count="client.onlineCount.value"
      :vpn-count="client.vpns.value.length"
      @toggle-connect="client.toggleConnect"
      @switch-gateway="client.switchGateway"
      @refresh="() => client.loadMyVPNs(true)"
      @logout="client.logout"
    />

    <main class="flex-1 min-w-0 flex flex-col">
      <TopologyHeader
        :session="client.session.value"
        :server-host="client.serverHost.value"
        :theme="theme"
        :connected="client.connected.value"
        :access-method="client.accessMethod.value"
        :local-port="client.localPort.value"
        :online-count="client.onlineCount.value"
        :total-count="client.vpns.value.length"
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
          :vpns="client.vpns.value"
          @select="(n) => (detailNode = n)"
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
