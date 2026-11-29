<template>
  <section class="min-w-0 space-y-4 border-l-2 border-line pl-4">
    <div class="flex flex-wrap items-center gap-2"><h3 class="font-medium">{{ t('matureProviders.importTitle') }}</h3></div>
    <p class="text-sm leading-relaxed text-ink-muted">{{ t('matureProviders.importNote') }}</p>
    <p v-if="error && !creating" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <div class="grid min-w-0 gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
      <div class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.title') }}</span><Select data-testid="provider-choice" :model-value="providerID" :options="providerOptions" :aria-label="t('matureProviders.title')" :disabled="busy" @update:model-value="providerID = Number($event)" @change="selectProvider" /></div>
      <button type="button" class="btn btn-ghost justify-self-start" :disabled="busy" @click="loadProviders">{{ t('matureProviders.refreshList') }}</button>
    </div>
    <div v-if="providerID" class="grid min-w-0 gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
      <div class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.chooseKey') }}</span><Select data-testid="provider-key-choice" v-model="keyID" :options="keyOptions" :aria-label="t('matureProviders.chooseKey')" :disabled="busy" @change="selected" /></div>
      <button type="button" class="btn btn-ghost justify-self-start" :disabled="busy" @click="loadKeys">{{ t('matureProviders.refreshKeys') }}</button>
    </div>
    <div v-if="providerID" class="flex flex-wrap gap-2"><button type="button" class="btn btn-ghost" :disabled="busy" @click="refreshSite">{{ t('matureProviders.refresh') }}</button><button type="button" class="btn btn-ghost" :disabled="busy" data-testid="provider-key-new" @click="openCreate">{{ t('matureProviders.createKey') }}</button></div>
    <BaseDialog :show="creating" :title="t('matureProviders.createKey')" :pending="busy" @close="creating = false">
      <div class="space-y-4">
        <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
        <div class="text-sm">{{ t('matureProviders.chooseGroup') }}<Select data-testid="provider-group-choice" v-model="groupID" class="mt-1" :options="groupOptions" :aria-label="t('matureProviders.chooseGroup')" :disabled="busy" @change="resetOperation" /></div>
        <button type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="loadGroups">{{ t('matureProviders.refreshGroups') }}</button>
        <p class="break-words text-sm text-ink-muted">{{ t('matureProviders.keyName') }}: {{ selectedGroup?.key_name || t('matureProviders.chooseGroupFirst') }}</p>
        <label class="flex min-h-11 items-start gap-2 text-sm leading-relaxed"><input v-model="confirmed" type="checkbox" class="mt-1 h-4 w-4 shrink-0 rounded border-line-strong text-primary-600 focus:ring-primary-500" :disabled="busy || uncertain" />{{ t('matureProviders.confirmKey') }}</label>
      </div>
      <template #footer>
        <div class="flex flex-wrap justify-end gap-2"><button type="button" class="btn btn-ghost" :disabled="busy" @click="creating = false">{{ t('matureProviders.cancel') }}</button><button type="button" class="btn btn-primary" :disabled="busy || !groupID || !confirmed || uncertain" @click="createKey">{{ t('matureProviders.create') }}</button></div>
      </template>
    </BaseDialog>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api/client'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import { listProviders, refreshProvider, type MatureProvider } from '@/api/admin/matureProviders'
export interface ProviderSelection { provider_id: number; provider_key_id: string }
interface Key { id: string; name: string; group_name: string; group_platform?: string; group_multiplier: number | null; available: boolean }
interface Group { id: string; name: string; platform?: string; multiplier: number | null; key_name: string }
const props = defineProps<{ platform: string }>()
const emit = defineEmits<{ select: [selection: ProviderSelection | null] }>()
const { t } = useI18n()
const providers = ref<MatureProvider[]>([]), keys = ref<Key[]>([]), groups = ref<Group[]>([])
const providerOptions = computed(() => [{ value: 0, label: t('matureProviders.chooseProvider') }, ...providers.value.map(p => ({ value: p.id, label: `${p.name} · ${p.site_type}`, disabled: !p.has_credential }))])
const keyOptions = computed(() => [{ value: '', label: t('matureProviders.chooseKey') }, ...keys.value.map(key => ({ value: key.id, label: `${key.name} · ${key.group_name} ${key.group_platform || ''} · ${key.group_multiplier ?? t('matureProviders.unknown')}`, disabled: !key.available }))])
const groupOptions = computed(() => [{ value: '', label: t('matureProviders.chooseGroup') }, ...groups.value.map(group => ({ value: group.id, label: `${group.name} · ${group.platform || ''} · ${group.multiplier ?? t('matureProviders.unknown')}` }))])
const providerID = ref(0), keyID = ref(''), groupID = ref(''), busy = ref(false), error = ref(''), creating = ref(false), confirmed = ref(false), uncertain = ref(false)
const provider = computed(() => providers.value.find(p => p.id === providerID.value)), selectedGroup = computed(() => groups.value.find(g => g.id === groupID.value))
let operationKey = ''
function selected() { emit('select', providerID.value && keyID.value ? { provider_id: providerID.value, provider_key_id: keyID.value } : null) }
function resetOperation() { confirmed.value = false; uncertain.value = false; operationKey = '' }
async function execute(work: () => Promise<void>) { if (busy.value) return; busy.value = true; error.value = ''; try { await work() } catch (e) { error.value = t((e as { status?: number })?.status === 409 ? 'matureProviders.conflict' : 'matureProviders.failed') } finally { busy.value = false } }
async function loadProviders() { await execute(async () => { const all: MatureProvider[] = []; for (let page = 1; ; page++) { const data = await listProviders({ search: '', status: '', page, page_size: 100 }); all.push(...data.items); if (all.length >= data.total || !data.items.length) break } providers.value = all; if (!provider.value) { providerID.value = 0; keyID.value = ''; selected() } }) }
async function fetchKeys() { const data = await api.get<{ keys: Key[] }>(`/admin/providers/${providerID.value}/keys`); keys.value = data.data.keys; if (!keys.value.some(k => k.id === keyID.value && k.available)) keyID.value = ''; selected() }
async function loadKeys() { await execute(fetchKeys) }
function selectProvider() { keyID.value = ''; keys.value = []; groups.value = []; resetOperation(); selected(); if (providerID.value) void loadKeys() }
async function refreshSite() { await execute(async () => { if (!provider.value) return; const updated = await refreshProvider(provider.value); providers.value = providers.value.map(p => p.id === updated.id ? updated : p); await fetchKeys() }) }
async function loadGroups() { await execute(async () => { const response = await api.get<{ groups: Group[] }>(`/admin/providers/${providerID.value}/groups`); groups.value = response.data.groups; if (!groups.value.some(g => g.id === groupID.value)) groupID.value = '' }) }
async function openCreate() { creating.value = true; resetOperation(); await loadGroups() }
async function createKey() {
  if (busy.value || !confirmed.value || !groupID.value || !provider.value || uncertain.value) return
  busy.value = true; error.value = ''; operationKey ||= crypto.randomUUID()
  try {
    const result = await api.post<{ key_id: string }>(`/admin/providers/${providerID.value}/keys`, { group_id: groupID.value, revision: provider.value.revision, confirm: true }, { headers: { 'Idempotency-Key': operationKey } })
    keyID.value = result.data.key_id || ''; creating.value = false; await fetchKeys()
  } catch (e) {
    const reason = (e as { reason?: string })?.reason
    if (reason === 'PROVIDER_KEY_CREATE_FAILED' || reason === 'PROVIDER_VALIDATION' || reason === 'PROVIDER_REVISION') {
      confirmed.value = false; operationKey = ''; error.value = t('matureProviders.keyRejected')
    } else {
      // A pending result or transport failure cannot prove the write failed.
      // Keep the operation blocked until the operator inspects upstream keys.
      uncertain.value = true; error.value = t('matureProviders.keyUncertain')
    }
  } finally { busy.value = false }
}
watch(() => props.platform, () => { providerID.value = 0; keyID.value = ''; selected() })
onMounted(loadProviders)
</script>
