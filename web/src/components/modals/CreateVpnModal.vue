<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import BaseModal from '../BaseModal.vue'
import type { CreateVpnPayload } from '../../types'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  close: []
  submit: [payload: CreateVpnPayload]
}>()

const form = reactive({
  name: '',
  project_code: '',
  description: '',
  driver_type: 'openvpn',
  runtime_mode: 'docker' as 'docker' | 'external',
  config_content: '',
  server_url: '',
  vpn_username: '',
  vpn_password: '',
  protocol_subtype: 'anyconnect',
  internal_proxy_addr: '',
  cidrsText: '10.10.0.0/16',
  domainsText: '',
})

const usesFileConfig = computed(
  () => form.driver_type === 'openvpn' || form.driver_type === 'wireguard'
)

watch(
  () => form.driver_type,
  (driver) => {
    form.runtime_mode = driver === 'external_agent' ? 'external' : 'docker'
  }
)

function handleConfigFileUpload(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    form.config_content = String(reader.result || '')
  }
  reader.readAsText(file)
}

function handleSubmit() {
  const cidrs = form.cidrsText
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean)
  const domains = form.domainsText
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean)

  let finalConfig = form.config_content
  if (!usesFileConfig.value) {
    const lines = [
      `SERVER=${form.server_url.trim()}`,
      `USERNAME=${form.vpn_username.trim()}`,
      `PASSWORD=${form.vpn_password}`,
    ]
    if (form.driver_type === 'openconnect') {
      lines.push(`PROTOCOL=${form.protocol_subtype}`)
    }
    finalConfig = lines.join('\n')
  }

  emit('submit', {
    name: form.name.trim(),
    project_code: form.project_code.trim(),
    description: form.description.trim(),
    driver_type: form.driver_type,
    runtime_mode: form.runtime_mode,
    config_content: finalConfig,
    internal_proxy_addr: form.internal_proxy_addr.trim(),
    route_rules: { cidrs, domains },
  })

  form.name = ''
  form.project_code = ''
  form.config_content = ''
  form.server_url = ''
  form.vpn_username = ''
  form.vpn_password = ''
  form.internal_proxy_addr = ''
}
</script>

<template>
  <BaseModal
    :open="props.open"
    title="新增 VPN 节点"
    subtitle="凭据入库前将使用 AES-256-GCM 加密存储"
    max-width="max-w-xl"
    @close="emit('close')"
  >
    <div class="space-y-5 text-xs">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">环境名称 *</label>
          <input v-model="form.name" placeholder="例如：甲方A 生产内网" class="field-control w-full px-3 py-2 text-[13px]" />
        </div>
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">项目代号</label>
          <input v-model="form.project_code" placeholder="proj-a" class="field-control w-full px-3 py-2 text-[13px] font-mono-code" />
        </div>
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">VPN 协议</label>
          <select v-model="form.driver_type" class="field-control w-full px-3 py-2 text-[13px] cursor-pointer">
            <option value="openvpn">OpenVPN</option>
            <option value="wireguard">WireGuard</option>
            <option value="openconnect">Cisco AnyConnect / OpenConnect</option>
            <option value="fortivpn">FortiClient (openfortivpn)</option>
            <option value="easyconnect">深信服 EasyConnect</option>
            <option value="external_agent">外置 VM Agent (aTrust / SecoClient)</option>
          </select>
        </div>
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">运行方式</label>
          <select v-model="form.runtime_mode" class="field-control w-full px-3 py-2 text-[13px] cursor-pointer">
            <option value="docker">Docker 隔离容器</option>
            <option value="external">外置虚拟机 Agent</option>
          </select>
        </div>
      </div>

      <div class="pt-4 border-t border-[var(--border-subtle)] space-y-3.5">
        <template v-if="usesFileConfig">
          <div class="flex items-center justify-between">
            <label class="text-[var(--ink-muted)]">
              {{ form.driver_type === 'openvpn' ? 'OpenVPN 配置 (.ovpn)' : 'WireGuard 配置 (wg0.conf)' }}
            </label>
            <label class="btn-ghost px-2.5 py-1 text-xs cursor-pointer">
              导入文件
              <input type="file" accept=".ovpn,.conf,.txt" @change="handleConfigFileUpload" class="hidden" />
            </label>
          </div>
          <textarea
            v-model="form.config_content"
            rows="5"
            class="field-control w-full px-3 py-2 font-mono-code text-xs"
            placeholder="粘贴配置文件内容或点击右上角导入"
          ></textarea>
        </template>

        <template v-else>
          <p v-if="form.runtime_mode === 'external'" class="px-3 py-2 rounded-md bg-[var(--intent-warning-soft)] border border-[var(--intent-warning-border)] text-[var(--intent-warning-text)] leading-relaxed">
            aTrust / SecoClient 需在虚拟机登录官方客户端并运行 vpn-agent，下方凭据将加密托管。
          </p>
          <div>
            <label class="block text-[var(--ink-muted)] mb-1.5">接入地址 *</label>
            <input v-model="form.server_url" placeholder="https://vpn.client-a.com:443" class="field-control w-full px-3 py-2 text-[13px] font-mono-code" />
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
            <div>
              <label class="block text-[var(--ink-muted)] mb-1.5">登录账号</label>
              <input v-model="form.vpn_username" placeholder="用户名" class="field-control w-full px-3 py-2 text-[13px]" />
            </div>
            <div>
              <label class="block text-[var(--ink-muted)] mb-1.5">登录密码</label>
              <input v-model="form.vpn_password" type="password" placeholder="加密存储" class="field-control w-full px-3 py-2 text-[13px]" />
            </div>
          </div>
          <div v-if="form.driver_type === 'openconnect'">
            <label class="block text-[var(--ink-muted)] mb-1.5">OpenConnect 兼容协议</label>
            <select v-model="form.protocol_subtype" class="field-control w-full px-3 py-2 text-[13px] cursor-pointer">
              <option value="anyconnect">Cisco AnyConnect (anyconnect)</option>
              <option value="gp">Palo Alto GlobalProtect (gp)</option>
              <option value="pulse">Pulse Connect Secure (pulse)</option>
              <option value="fortinet">Fortinet SSL VPN (fortinet)</option>
            </select>
          </div>
          <div v-if="form.runtime_mode === 'external'">
            <label class="block text-[var(--ink-muted)] mb-1.5">Agent 内部 SOCKS5 地址（可留空等待心跳上报）</label>
            <input v-model="form.internal_proxy_addr" placeholder="192.168.10.50:1080" class="field-control w-full px-3 py-2 text-[13px] font-mono-code" />
          </div>
        </template>
      </div>

      <div class="pt-4 border-t border-[var(--border-subtle)] grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">接管网段 CIDR</label>
          <textarea v-model="form.cidrsText" rows="2" class="field-control w-full px-3 py-2 font-mono-code text-xs"></textarea>
        </div>
        <div>
          <label class="block text-[var(--ink-muted)] mb-1.5">接管域名后缀</label>
          <textarea v-model="form.domainsText" rows="2" placeholder="internal.client-a.com" class="field-control w-full px-3 py-2 font-mono-code text-xs"></textarea>
        </div>
      </div>
    </div>

    <template #footer>
      <button type="button" @click="emit('close')" class="btn-ghost px-4 py-2 text-xs cursor-pointer">取消</button>
      <button type="button" @click="handleSubmit" class="btn-primary px-4 py-2 text-xs font-medium cursor-pointer">创建节点</button>
    </template>
  </BaseModal>
</template>
