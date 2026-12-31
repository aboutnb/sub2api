<template>
  <section class="api-probe query-controls reference-native-selects" :aria-label="t('helpCenter.api')">
    <div class="probe-grid">
      <div class="probe-field">
        <label for="help-api-group">{{ t('helpCenter.group') }}</label>
        <select id="help-api-group" v-model="groupId" class="input">
          <option v-if="!groups.length" value="">{{ t('helpCenter.choose') }}</option>
          <option v-for="item in groups" :key="item.id" :value="String(item.id)">{{ item.name }}</option>
        </select>
      </div>
      <div class="probe-field">
        <label for="help-api-model">{{ t('helpCenter.model') }}</label>
        <select id="help-api-model" v-model="selectedModel" class="input" :disabled="modelsLoading || !modelOptions.length">
          <option v-if="!modelOptions.length" value="">{{ t(modelsLoading ? 'common.loading' : 'helpCenter.noModels') }}</option>
          <option v-for="model in modelOptions" :key="model" :value="model">{{ model }}</option>
        </select>
      </div>
      <div class="probe-field">
        <label for="help-api-key">{{ t('helpCenter.probe.key') }}</label>
        <select id="help-api-key" v-model="keyId" class="input" :disabled="keysLoading || !keys.length">
          <option v-if="!keys.length" value="">{{ t(keysLoading ? 'common.loading' : 'helpCenter.probe.noKey') }}</option>
          <option v-for="item in keys" :key="item.id" :value="String(item.id)">{{ item.name }} · {{ item.key.endsWith('****') ? item.key : maskApiKey(item.key) }}</option>
        </select>
      </div>
    </div>
    <p v-if="!groups.length" class="probe-note">{{ t('helpCenter.noGroups') }} <RouterLink to="/keys">{{ t('helpCenter.openKeys') }}</RouterLink></p>
    <p v-else-if="!keysLoading && !keysError && !keys.length" class="probe-note">{{ t('helpCenter.probe.noKey') }} <RouterLink to="/keys">{{ t('helpCenter.openKeys') }}</RouterLink></p>
    <p v-if="keyTotal > keys.length" class="probe-note">{{ t('helpCenter.probe.keyLimit') }}</p>
    <button v-if="modelsError || keysError" type="button" class="btn btn-secondary" @click="reload">{{ t('helpCenter.retry') }}</button>
    <nav v-if="choice.protocols.length > 1" class="probe-protocols" :aria-label="t('helpCenter.probe.protocol')">
      <button v-for="item in choice.protocols" :key="item" type="button" class="btn btn-ghost" :aria-pressed="protocol === item" @click="chooseProtocol(item)">{{ t(`helpCenter.probe.${item}`) }}</button>
    </nav>
    <p v-if="choice.protocols.length > 1 && !protocol" class="probe-note">{{ t('helpCenter.probe.chooseProtocol') }}</p>
    <div v-if="selectedKey" class="probe-field mb-3">
      <label for="probe-secret">{{ t('helpCenter.probe.secret') }}</label>
      <input id="probe-secret" ref="secretField" class="input" type="password" autocomplete="off"
        :disabled="sending" spellcheck="false" aria-describedby="probe-hint" @input="checkSecret" />
      <p id="probe-hint" class="probe-note">{{ t(invalidSecret ? 'helpCenter.probe.mismatch' : 'helpCenter.probe.temporary') }}</p>
    </div>
    <div class="probe-actions">
      <button type="button" class="btn btn-primary" :disabled="!sending && !canSend" @click="send">{{ sending ? t('helpCenter.probe.stop') : t('helpCenter.probe.send') }}</button>
      <p>{{ t('helpCenter.probe.quota') }}</p>
    </div>
    <HelpCodeBlock v-if="previewView" :content="previewView.preview" :label="previewView.label" language="shell" />
    <div v-if="result" class="probe-result" aria-live="polite">
      <div class="probe-meta">
        <span v-if="result.kind === 'http'">{{ t('helpCenter.probe.status') }} <strong>{{ result.status }}</strong></span>
        <span v-else>{{ kindLabel }}</span>
        <span>{{ t('helpCenter.probe.latency') }} <strong>{{ result.latencyMs }} ms</strong></span>
        <span v-if="result.requestId">{{ t('helpCenter.probe.requestId') }} <strong>{{ result.requestId }}</strong></span>
      </div>
      <pre v-if="result.body" class="probe-body">{{ result.body }}</pre>
      <p v-if="result.truncated" class="probe-note">{{ t('helpCenter.probe.truncated') }}</p>
    </div>
    <p v-else class="probe-note">{{ t('helpCenter.probe.idle') }}</p>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import HelpCodeBlock from './HelpCodeBlock.vue'
import { keysAPI } from '@/api/keys'
import { userGroupsAPI } from '@/api/groups'
import type { ApiKey, Group } from '@/types'
import { sortHelpModels } from '@/utils/helpModels'
import { HELP_API_TIMEOUT_MS, buildHelpApiRequest, helpApiProtocols, maskApiKey, readHelpApiBody, type HelpApiProtocol } from '@/utils/helpApiProbe'

const props = defineProps<{ groups: Group[]; baseUrl: string; initialGroup?: string }>()
const { t } = useI18n()
const groupId = ref(props.initialGroup || '')
const modelOptions = ref<string[]>([])
const selectedModel = ref('')
const modelsLoading = ref(false)
const modelsError = ref(false)
const keys = ref<ApiKey[]>([])
const keyTotal = ref(0)
const keyId = ref('')
const keysLoading = ref(false)
const keysError = ref(false)
const protocol = ref<HelpApiProtocol | null>(null)
const sending = ref(false)
const result = ref<ProbeView | null>(null)
let loadToken = 0
let loadAbort: AbortController | undefined
let probeToken = 0
let probeAbort: AbortController | undefined

interface ProbeView {
  kind: 'http' | 'timeout' | 'aborted' | 'network'
  status?: number
  latencyMs: number
  requestId?: string
  body?: string
  truncated?: boolean
}

const group = computed(() => props.groups.find(item => String(item.id) === groupId.value))
const choice = computed(() => group.value ? helpApiProtocols(group.value, selectedModel.value) : { protocols: [], defaultProtocol: null })
const selectedKey = computed(() => keys.value.find(item => String(item.id) === keyId.value))
const secretField = ref<HTMLInputElement>()
const ready = ref(false)
const invalidSecret = ref(false)
function checkSecret() {
  const value = secretField.value?.value.trim() || ''
  const masked = selectedKey.value?.key || ''
  const prefix = masked.endsWith('****') ? masked.slice(0, -4) : ''
  invalidSecret.value = !!value && (/[\s*]/.test(value) || !value.startsWith(prefix) || value === prefix || value === 'YOUR_API_KEY')
  ready.value = !!value && !invalidSecret.value
}
function clearSecret() {
  if (secretField.value) secretField.value.value = ''
  ready.value = false
  invalidSecret.value = false
}
const canSend = computed(() => Boolean(ready.value && group.value && selectedModel.value && selectedKey.value && protocol.value && !modelsLoading.value && !keysLoading.value && !modelsError.value && !keysError.value))
const previewView = computed(() => {
  if (!group.value || !protocol.value || !selectedModel.value) return null
  const request = buildHelpApiRequest({ baseUrl: props.baseUrl, platform: group.value.platform, protocol: protocol.value, model: selectedModel.value, apiKey: selectedKey.value?.key || '' })
  return { preview: request.preview, label: requestLabel(request.url) }
})
const kindLabel = computed(() => {
  if (result.value?.kind === 'timeout') return t('helpCenter.probe.timeout')
  if (result.value?.kind === 'aborted') return t('helpCenter.probe.aborted')
  if (result.value?.kind === 'network') return t('helpCenter.probe.network')
  return ''
})

function requestLabel(url: string) {
  try { return `POST ${new URL(url, 'https://placeholder.local').pathname}` } catch { return 'POST' }
}
function chooseProtocol(item: HelpApiProtocol) { protocol.value = item }
function resetProbe() {
  clearSecret()
  probeToken += 1
  probeAbort?.abort()
  probeAbort = undefined
  sending.value = false
  result.value = null
}
function formatProbeBody(text: string, truncated: boolean) {
  if (truncated) return text
  try { return JSON.stringify(JSON.parse(text), null, 2) } catch { return text }
}
async function reload() {
  resetProbe()
  loadAbort?.abort()
  const controller = new AbortController()
  loadAbort = controller
  const token = ++loadToken
  modelOptions.value = []
  selectedModel.value = ''
  keys.value = []
  keyId.value = ''
  keyTotal.value = 0
  modelsError.value = false
  keysError.value = false
  const current = group.value
  protocol.value = current ? helpApiProtocols(current, '').defaultProtocol : null
  if (!current) return
  modelsLoading.value = true
  keysLoading.value = true
  try {
    const [modelResult, keyResult] = await Promise.allSettled([
      userGroupsAPI.getHelpModels(current.id, controller.signal),
      keysAPI.list(1, 100, { group_id: current.id, status: 'active' }, { signal: controller.signal })
    ])
    if (token !== loadToken || controller.signal.aborted) return
    if (modelResult.status === 'fulfilled') {
      modelOptions.value = sortHelpModels(modelResult.value.map(item => item.id))
      selectedModel.value = modelOptions.value[0] || ''
    } else modelsError.value = true
    if (keyResult.status === 'fulfilled') {
      keys.value = (keyResult.value.items || []).filter(k => k.status === 'active' && k.group_id === current.id && k.purpose !== 'image_studio' && !!k.key)
      keyTotal.value = keyResult.value.total || keys.value.length
      keyId.value = String(keys.value[0]?.id || '')
    } else keysError.value = true
    protocol.value = helpApiProtocols(current, selectedModel.value).defaultProtocol
  } finally {
    if (token === loadToken) {
      modelsLoading.value = false
      keysLoading.value = false
    }
  }
}
async function send() {
  if (sending.value) {
    probeAbort?.abort()
    return
  }
  checkSecret()
  if (!canSend.value || !secretField.value || !group.value || !protocol.value || !selectedKey.value) return
  const credential = secretField.value.value.trim()
  clearSecret()
  const token = ++probeToken
  const controller = new AbortController()
  probeAbort = controller
  let timedOut = false
  const timer = window.setTimeout(() => {
    timedOut = true
    controller.abort()
  }, HELP_API_TIMEOUT_MS)
  sending.value = true
  result.value = null
  const started = performance.now()
  try {
    const request = buildHelpApiRequest({
      baseUrl: props.baseUrl,
      platform: group.value.platform,
      protocol: protocol.value,
      model: selectedModel.value,
      apiKey: credential
    })
    const response = await fetch(request.url, {
      method: request.method,
      headers: request.headers,
      body: JSON.stringify(request.body),
      signal: controller.signal,
      credentials: 'omit',
      redirect: 'error',
      cache: 'no-store'
    })
    const limited = await readHelpApiBody(response)
    if (token !== probeToken) return
    result.value = {
      kind: 'http',
      status: response.status,
      latencyMs: Math.round(performance.now() - started),
      requestId: (response.headers.get('x-request-id') || '').split(credential).join('****'),
      body: formatProbeBody(limited.text.split(credential).join('****'), limited.truncated),
      truncated: limited.truncated
    }
  } catch (error) {
    if (token !== probeToken) return
    const latencyMs = Math.round(performance.now() - started)
    if (timedOut) result.value = { kind: 'timeout', latencyMs }
    else if (error instanceof DOMException && error.name === 'AbortError') result.value = { kind: 'aborted', latencyMs }
    else result.value = { kind: 'network', latencyMs }
  } finally {
    window.clearTimeout(timer)
    if (token === probeToken) {
      sending.value = false
      probeAbort = undefined
    }
  }
}

watch(() => props.initialGroup, id => {
  if (props.groups.some(item => String(item.id) === id)) groupId.value = id || ''
})
watch(() => props.groups.map(item => item.id).join(','), () => {
  if (!props.groups.some(item => String(item.id) === groupId.value)) groupId.value = String(props.groups[0]?.id || '')
}, { immediate: true })
watch(groupId, () => { void reload() }, { immediate: true })
watch(selectedModel, () => {
  if (group.value) {
    const next = helpApiProtocols(group.value, selectedModel.value)
    if (!protocol.value || !next.protocols.includes(protocol.value)) protocol.value = next.defaultProtocol
  }
  resetProbe()
})
watch([protocol, keyId], resetProbe)
onBeforeUnmount(() => {
  loadAbort?.abort()
  resetProbe()
})
</script>

<style scoped>
.api-probe { margin: 0 0 2rem; }
.probe-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: .75rem; }
.probe-field { display: grid; min-width: 0; gap: 6px; }
.probe-field label { font-size: 12px; font-weight: 500; color: var(--av-color-text-muted); }
.probe-field select { min-width: 0; width: 100%; color: var(--av-color-text-strong); }
.probe-field select:disabled { color: var(--av-color-text-muted); }
:global(:root.dark) .probe-field select { color-scheme: dark; }
.probe-protocols { display: flex; flex-wrap: wrap; gap: .4rem; margin-top: .75rem; }
.probe-actions { display: flex; align-items: center; flex-wrap: wrap; gap: .75rem 1rem; margin-top: .9rem; }
.probe-actions p, .probe-note { margin: .75rem 0 0; color: var(--av-color-text-muted); font-size: .75rem; line-height: 1.6; }
.probe-actions p { margin: 0; }
.probe-result { margin-top: 1rem; padding: 1rem 0; border-top: 1px solid var(--av-line); }
.probe-meta { display: flex; flex-wrap: wrap; gap: .5rem 1.25rem; color: var(--av-color-text-muted); font-size: .75rem; }
.probe-meta strong { color: var(--av-color-text-default); font-weight: 650; }
.probe-body { margin: .75rem 0 0; overflow-x: auto; white-space: pre-wrap; color: var(--av-color-text-default); font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace; font-size: 12px; line-height: 1.6; }
@media (max-width: 800px) { .probe-grid { grid-template-columns: minmax(0, 1fr); } }
</style>
