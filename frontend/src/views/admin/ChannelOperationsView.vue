<template>
  <AppLayout>
    <div class="channel-operations-workspace mx-auto max-w-7xl space-y-6 text-ink">
      <header class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-3">
        <div><h1 class="text-xl font-semibold text-ink-strong">{{ t('channelOps.title') }}</h1><p class="mt-1 text-sm text-ink-muted">{{ t('channelOps.classificationNote') }}</p></div>
        <button type="button" class="btn btn-ghost" :disabled="loading || busy || !!pendingAction || !channelId" @click="load"><Icon name="refresh" size="sm" :class="{ 'animate-spin motion-reduce:animate-none': loading }" />{{ t('channelOps.refresh') }}</button>
      </header>
      <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ error }}</p>
      <p v-if="notice" role="status" class="text-sm text-emerald-700 dark:text-emerald-300">{{ notice }}</p>

      <p v-if="channelsLoading" role="status" class="py-4 text-sm text-ink-muted">{{ t('common.loading') }}</p>
      <EmptyState v-else-if="!channels.length && !error" :title="t('channelOps.noActiveChannels')" :description="t('channelOps.noActiveChannelsHint')" :action-text="t('admin.channels.title')" action-to="/admin/channels/pricing" :action-icon="false" />
      <section v-if="channels.length" class="space-y-2">
        <div class="filter-grid channel-filter-grid">
          <label class="min-w-0 space-y-1 text-sm"><span>{{ t('channelOps.channel') }}</span><Select :model-value="channelId" :options="channelOptions" :aria-label="t('channelOps.channel')" :disabled="busy || !!pendingAction" @update:model-value="channelId = Number($event)" @change="load" /></label>
          <label class="min-w-0 space-y-1 text-sm"><span>{{ t('channelOps.searchAccount') }}</span><input v-model.trim="search" class="input w-full" maxlength="200" :disabled="busy || !!pendingAction" @keydown.enter.prevent="load" /></label>
          <button type="button" class="btn btn-ghost" :disabled="!channelId || loading || busy || !!pendingAction" @click="load"><Icon name="search" size="sm" />{{ t('channelOps.apply') }}</button>
        </div>
        <div v-if="catalog" class="text-xs text-gray-500">{{ t('channelOps.revision') }} {{ catalog.revision }} · {{ t('channelOps.accounts') }} {{ catalog.total }}</div>
      </section>

      <section v-if="catalog" class="space-y-3">
        <div v-if="catalog.metrics" class="channel-operations-metrics">
          <h2 class="font-semibold">{{ t('channelOps.lastDay') }}</h2>
          <dl class="grid grid-cols-1 gap-5 sm:grid-cols-3">
            <div><dt>{{ t('channelOps.requests') }}</dt><dd>{{ catalog.metrics.requests }}</dd><p>{{ t('channelOps.streamingSamples') }} {{ catalog.metrics.stream_samples }}</p></div>
            <div><dt>TTFT P50 / P90 / P95 (ms)</dt><dd>{{ catalog.metrics.p50_ms ?? '—' }} / {{ catalog.metrics.p90_ms ?? '—' }} / {{ catalog.metrics.p95_ms ?? '—' }}</dd></div>
            <div><dt>{{ t('channelOps.probes') }}</dt><dd>{{ catalog.metrics.passed }} / {{ catalog.metrics.probes }}</dd><p>{{ t('channelOps.errorRecords') }} {{ catalog.metrics.error_records }}</p></div>
          </dl>
        </div>
        <details v-if="catalog.models?.length" class="border-b border-line pb-4">
          <summary class="cursor-pointer py-3 text-sm font-medium focus-visible:outline-primary-500">{{ t('channelOps.modelDetail') }}</summary>
          <DataTable :columns="modelColumns" :data="catalog.models" :caption="t('channelOps.modelDetail')" :row-key="modelRowKey" data-testid="channel-models-table">
            <template #cell-model="{ row }"><span class="break-all">{{ row.public || '·' }} / {{ row.recorded || '·' }} / {{ row.upstream || '·' }}</span></template>
            <template #cell-ttft="{ row }"><span class="tabular-nums">{{ row.p50 ?? '·' }} / {{ row.p90 ?? '·' }} / {{ row.p95 ?? '·' }}</span></template>
          </DataTable>
        </details>
        <h2 class="font-semibold">{{ t('channelOps.accounts') }}</h2>
        <div class="operations-table-scroll" role="region" :aria-label="t('channelOps.accounts')" tabindex="0">
          <table class="channel-account-table w-full min-w-[1040px] text-left text-sm">
            <caption class="sr-only">{{ t('channelOps.accounts') }}</caption>
            <thead><tr class="text-gray-500"><th class="py-3">{{ t('channelOps.account') }}</th><th>{{ t('channelOps.platform') }}</th><th>{{ t('channelOps.status') }}</th><th>{{ t('channelOps.performance24h') }}</th><th>{{ t('channelOps.currentUpstream') }}</th><th>{{ t('channelOps.assignTo') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="account in catalog.accounts" :key="account.id" class="border-t border-line">
                <td class="max-w-52 break-words"><span class="account-field-label">{{ t('channelOps.account') }}</span><span class="font-medium">{{ account.name }}</span><span class="mt-1 block text-xs text-ink-muted">#{{ account.id }}</span></td>
                <td><span class="account-field-label">{{ t('channelOps.platform') }}</span>{{ account.platform }}</td>
                <td><span class="account-field-label">{{ t('channelOps.status') }}</span><span>{{ account.status }}</span><span class="mt-1 block text-xs text-ink-muted">{{ account.eligible ? t('channelOps.eligible') : t('channelOps.retired') }}</span></td>
                <td class="account-wide tabular-nums">
                  <span class="account-field-label">{{ t('channelOps.performance24h') }}</span>
                  <p>{{ t('channelOps.requests') }} {{ account.requests_24h }}</p>
                  <p class="mt-1 whitespace-nowrap text-xs text-ink-muted">TTFT P50/P90/P95</p>
                  <p class="whitespace-nowrap text-xs text-ink-muted">{{ account.ttft_p50_ms ?? '—' }}/{{ account.ttft_p90_ms ?? '—' }}/{{ account.ttft_p95_ms ?? '—' }} ms ({{ account.ttft_samples_24h }})</p>
                </td>
                <td class="max-w-48 break-words"><span class="account-field-label">{{ t('channelOps.currentUpstream') }}</span>{{ nameOf(account.upstream_id) }}</td>
                <td class="account-wide"><span class="account-field-label">{{ t('channelOps.assignTo') }}</span><Select :model-value="targets[account.id]" :options="upstreamOptions" class="min-w-40 max-w-60" :aria-label="`${t('channelOps.assignTo')} ${account.name} #${account.id}`" :disabled="busy || !account.eligible" @update:model-value="targets[account.id] = Number($event)" /></td>
                <td class="text-right">
                  <button v-if="targets[account.id] && targets[account.id] !== account.upstream_id" class="btn btn-ghost btn-sm whitespace-nowrap" :aria-label="`${t('channelOps.assign')} ${account.name} #${account.id}`" :disabled="busy || !account.eligible" @click="assign(account)">{{ t('channelOps.assign') }}</button>
                  <button v-else-if="account.upstream_id" class="btn btn-ghost btn-sm whitespace-nowrap" :aria-label="`${t('channelOps.detach')} ${account.name} #${account.id}`" :disabled="busy" @click="detach(account)">{{ t('channelOps.detach') }}</button>
                </td>
              </tr>
              <tr v-if="!catalog.accounts.length"><td colspan="7" class="py-6 text-center text-gray-500">{{ t('channelOps.noAccounts') }}</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <div v-if="channelId" class="channel-operations-setup">
      <ChannelKeyOnboarding v-if="channelId" :key="channelId" :groups="channels.find(item => item.id === channelId)?.group_ids || []" @created="load" />
      <section v-if="channelId" class="space-y-4">
        <SupplierCosts :key="channelId" :channel="channelId" />
        <form class="flex flex-wrap items-end gap-3" @submit.prevent="saveUpstream">
          <label class="w-full max-w-sm space-y-1 text-sm"><span>{{ editingUpstream ? t('channelOps.renameUpstream') : t('channelOps.newUpstream') }}</span><input v-model.trim="upstreamName" class="input w-full" maxlength="100" required /></label>
          <button class="btn btn-primary" :disabled="busy || loading">{{ editingUpstream ? t('channelOps.save') : t('channelOps.addUpstream') }}</button>
          <button v-if="editingUpstream" type="button" class="btn btn-ghost" @click="cancelEdit">{{ t('channelOps.cancel') }}</button>
        </form>

        <DataTable :columns="upstreamColumns" :data="catalog?.upstreams || []" :loading="loading" :caption="t('channelOps.upstream')" row-key="id" data-testid="channel-upstreams-table">
          <template #cell-name="{ row }"><span class="break-all font-medium">{{ row.name }}</span></template>
          <template #cell-members="{ row }"><span class="tabular-nums">{{ row.members }}</span></template>
          <template #cell-actions="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <button type="button" class="btn btn-ghost" :aria-label="`${t('channelOps.edit')} ${row.name}`" :disabled="busy" @click="edit(row)"><Icon name="edit" size="sm" />{{ t('channelOps.edit') }}</button>
              <button type="button" class="btn btn-ghost text-danger" :aria-label="`${t('channelOps.delete')} ${row.name}`" :disabled="busy" @click="remove(row)"><Icon name="trash" size="sm" />{{ t('channelOps.delete') }}</button>
            </div>
          </template>
          <template #empty><p class="text-sm text-ink-muted">{{ t('channelOps.noUpstreams') }}</p></template>
        </DataTable>
      </section>

      </div>
      <details @toggle="providerPanelOpen = ($event.target as HTMLDetailsElement).open"><summary>{{ t('matureProviders.title') }}</summary><MatureProvidersPanel v-if="providerPanelOpen" /></details>
    </div>
    <ConfirmDialog
      :show="!!pendingAction"
      :title="t(pendingAction?.kind === 'detach' ? 'channelOps.detach' : 'channelOps.delete')"
      :message="pendingAction ? t(pendingAction.kind === 'detach' ? 'channelOps.confirmDetach' : 'channelOps.confirmDelete', { name: pendingAction.name }) : ''"
      :pending="busy"
      danger
      @cancel="cancelAction"
      @confirm="confirmAction"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import ChannelKeyOnboarding from '@/components/admin/operations/ChannelKeyOnboarding.vue'
import SupplierCosts from '@/components/admin/operations/SupplierCosts.vue'
import MatureProvidersPanel from '@/components/admin/operations/MatureProvidersPanel.vue'
import channelsAPI, { type Channel } from '@/api/admin/channels'
import { channelOperationsAPI, type Account, type Catalog, type Upstream, type Mutation } from '@/api/admin/channelOperations'

const { t } = useI18n()
const upstreamColumns = computed(() => [
  { key: 'name', label: t('channelOps.upstream') },
  { key: 'members', label: t('channelOps.members') },
  { key: 'actions', label: t('channelOps.actions') },
])
const modelColumns = computed(() => [
  { key: 'model', label: t('channelOps.modelPath') },
  { key: 'requests', label: t('channelOps.requests') },
  { key: 'samples', label: t('channelOps.streamingSamples') },
  { key: 'ttft', label: 'TTFT P50 / P90 / P95 (ms)' },
])
const modelRowKey = (row: { public: string; recorded: string; upstream: string }) => JSON.stringify([row.public, row.recorded, row.upstream])
const channels = ref<Channel[]>([]), channelId = ref(0), search = ref(''), catalog = ref<Catalog | null>(null)
const channelOptions = computed(() => [
  { value: 0, label: t('channelOps.selectChannel') },
  ...channels.value.map(channel => ({ value: channel.id, label: `${channel.name} · #${channel.id}` }))
])
const upstreamOptions = computed(() => [
  { value: 0, label: t('channelOps.unassigned') },
  ...(catalog.value?.upstreams || []).map(item => ({ value: item.id, label: item.name }))
])
const loading = ref(false), busy = ref(false), error = ref(''), notice = ref('')
const channelsLoading = ref(true)
const upstreamName = ref(''), editingUpstream = ref<Upstream | null>(null), targets = reactive<Record<number, number>>({})
let requestVersion = 0
const providerPanelOpen = ref(false)
const pendingAction = ref<{ kind: 'delete' | 'detach'; id: number; name: string; upstreamId: number; channelId: number; revision: number } | null>(null)
function cancelAction() { if (!busy.value) pendingAction.value = null }
function requestAction(kind: 'delete' | 'detach', id: number, name: string, upstreamId = 0) {
  if (!catalog.value || loading.value || busy.value || pendingAction.value) return
  pendingAction.value = { kind, id, name, upstreamId, channelId: channelId.value, revision: catalog.value.revision }
}
async function confirmAction() {
  const action = pendingAction.value
  if (!action || busy.value) return
  if (!catalog.value || loading.value || channelId.value !== action.channelId || catalog.value.revision !== action.revision) {
    pendingAction.value = null
    error.value = t('channelOps.conflict')
    return
  }
  try {
    await mutate(action.kind === 'delete'
      ? { action: 'delete_upstream', upstream_id: action.id, confirm: true }
      : { action: 'detach', account_id: action.id, expected_upstream_id: action.upstreamId, confirm: true })
  } finally { pendingAction.value = null }
}

async function loadChannels() {
  try { channels.value = (await channelsAPI.list(1, 100, { status: 'active' })).items; if (!channelId.value && channels.value.length) channelId.value = channels.value[0].id } catch { error.value = t('channelOps.loadFailed') }
  finally { channelsLoading.value = false }
}
async function load() {
  catalog.value = null
  if (!channelId.value) { ++requestVersion; loading.value = false; return }
  const version = ++requestVersion; loading.value = true; error.value = ''; notice.value = ''
  try {
    const result = await channelOperationsAPI.catalog(channelId.value, { search: search.value, page: 1, page_size: 100 })
    if (version !== requestVersion) return
    catalog.value = result
    for (const account of result.accounts) targets[account.id] = account.upstream_id
  } catch { if (version === requestVersion) error.value = t('channelOps.loadFailed') } finally { if (version === requestVersion) loading.value = false }
}
function nameOf(id: number) { return catalog.value?.upstreams.find(item => item.id === id)?.name || (id ? `#${id}` : t('channelOps.unassigned')) }
function edit(item: Upstream) { editingUpstream.value = item; upstreamName.value = item.name }
function cancelEdit() { editingUpstream.value = null; upstreamName.value = '' }
async function mutate(input: Omit<Mutation, 'revision'>) {
  if (!catalog.value || loading.value || busy.value) return
  busy.value = true; error.value = ''; notice.value = ''
  try { await channelOperationsAPI.mutate(channelId.value, { ...input, revision: catalog.value.revision }); cancelEdit(); await load(); notice.value = t('channelOps.saved') }
  catch (failure) { await load(); error.value = (failure as { response?: { status?: number } }).response?.status === 409 ? t('channelOps.conflict') : t('channelOps.saveFailed') }
  finally { busy.value = false }
}
async function saveUpstream() { await mutate({ action: editingUpstream.value ? 'update_upstream' : 'create_upstream', upstream_id: editingUpstream.value?.id, name: upstreamName.value.trim() }) }
function remove(item: Upstream) { requestAction('delete', item.id, item.name) }
async function assign(account: Account) { const upstreamId = targets[account.id] || 0; if (!upstreamId) { await detach(account); return } await mutate({ action: 'assign', account_id: account.id, upstream_id: upstreamId, expected_upstream_id: account.upstream_id, confirm: !!account.upstream_id }) }
function detach(account: Account) { requestAction('detach', account.id, account.name, account.upstream_id) }

onMounted(async () => { await loadChannels(); await load() })
</script>

<style scoped>
.channel-filter-grid.filter-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto;
  align-items: end;
  max-width: 56rem;
}
.channel-filter-grid.filter-grid > * { width: auto; }
@media (max-width: 639px) {
  .channel-filter-grid.filter-grid { grid-template-columns: minmax(0, 1fr) auto; }
  .channel-filter-grid > :first-child { grid-column: 1 / -1; }
}
.operations-table-scroll {
  overflow-x: auto;
  border-radius: 0.5rem;
}

.operations-table-scroll:focus-visible {
  outline: 2px solid rgb(var(--av-rgb-focus));
  outline-offset: 2px;
}

.account-field-label { display: none; }
@media (max-width: 767px) {
  .channel-account-table,
  .channel-account-table tbody { display: block; min-width: 0; }
  .channel-account-table thead { display: none; }
  .channel-account-table tbody tr {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px 16px;
    padding-block: 16px;
  }
  .channel-operations-workspace .channel-account-table td {
    min-width: 0;
    max-width: none;
    padding: 0;
    overflow-wrap: anywhere;
    text-align: left;
  }
  .channel-account-table .account-wide,
  .channel-account-table td:first-child,
  .channel-account-table td:nth-child(5),
  .channel-account-table td:last-child,
  .channel-account-table td[colspan] { grid-column: 1 / -1; }
  .channel-account-table td select { width: 100%; max-width: none; min-width: 0; }
  .channel-account-table td p { white-space: normal; }
  .account-field-label {
    display: block;
    margin-bottom: 4px;
    font-size: 12px;
    color: var(--av-color-text-muted);
  }
}
</style>
