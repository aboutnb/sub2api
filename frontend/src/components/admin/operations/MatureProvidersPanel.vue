<template>
  <section class="space-y-4" :aria-label="t('matureProviders.title')">
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <div class="flex items-center gap-2"><h2 class="text-base font-semibold">{{ t('matureProviders.title') }}</h2></div>
        <p class="mt-1 text-sm leading-6 text-ink-muted">{{ t('matureProviders.description') }}</p>
      </div>
      <button type="button" class="btn btn-primary btn-sm" data-testid="provider-add" :disabled="busy !== null || saving" @click="edit()">{{ t('matureProviders.add') }}</button>
    </header>
    <form class="query-controls grid grid-cols-1 gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(140px,200px)_auto]" @submit.prevent="search">
      <input v-model="query" :aria-label="t('matureProviders.search')" :placeholder="t('matureProviders.search')" class="input min-w-0 flex-1" maxlength="120" />
      <Select v-model="status" :aria-label="t('matureProviders.status')" :options="statusOptions" />
      <button class="btn btn-ghost" :disabled="loading">{{ t('matureProviders.search') }}</button>
    </form>
    <p v-if="error && !formOpen" role="alert" class="border-l-2 border-red-400 pl-3 text-sm text-red-700 dark:text-red-300">{{ error }}</p>
    <p v-if="loading" role="status" class="text-sm text-gray-500">{{ t('matureProviders.loading') }}</p>
    <p v-else-if="!error && !providers.length" class="py-10 text-center text-gray-500">{{ t('matureProviders.empty') }}</p>
    <div v-else-if="providers.length" class="divide-y divide-line">
      <article v-for="p in providers" :key="p.id" class="min-w-0 space-y-4 py-5 first:pt-0">
        <div class="grid min-w-0 gap-3 lg:grid-cols-[minmax(0,1fr)_auto]">
        <div class="flex min-w-0 items-start justify-between gap-3">
          <div class="min-w-0"><h3 class="break-words font-semibold">{{ p.name }}</h3><a :href="p.base_url" target="_blank" rel="noopener noreferrer" class="mt-1 block break-all text-sm text-primary-600 underline">{{ p.base_url }}</a></div>
          <span class="shrink-0 rounded-full px-2.5 py-1 text-xs" :class="p.status === 'connected' ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950' : 'bg-gray-100 text-gray-600 dark:bg-dark-800 dark:text-gray-300'">{{ t(`matureProviders.${p.status}`) }}</span>
        </div>
        <div class="flex flex-wrap items-start gap-1" role="group" :aria-label="p.name">
          <button type="button" class="btn btn-ghost btn-sm" :disabled="busy !== null || saving || !p.has_credential" @click="refresh(p)">{{ t('matureProviders.refresh') }}</button>
          <button type="button" class="btn btn-ghost btn-sm" :data-testid="'provider-' + p.id + '-edit'" :disabled="busy !== null || saving" @click="edit(p)">{{ t('matureProviders.edit') }}</button>
          <a class="btn btn-ghost btn-sm" :href="p.base_url" target="_blank" rel="noopener noreferrer">{{ t('matureProviders.login') }}</a>
          <button type="button" class="btn btn-ghost text-danger" :disabled="busy !== null || saving" @click="deleting = p">{{ t('matureProviders.remove') }}</button>
        </div>
        </div>
        <dl class="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4">
          <div v-for="metric in metrics" :key="metric" class="min-w-0"><dt class="text-xs text-gray-500">{{ t(`matureProviders.${metric}`) }}</dt><dd :data-testid="`provider-${p.id}-${metric}`" class="mt-1 break-words text-sm font-medium">{{ amount(p, metric) }}</dd></div>
        </dl>
        <p v-if="lowBalance(p)" class="border-l-2 border-amber-500 py-1 pl-3 text-sm text-amber-800 dark:text-amber-300">{{ t('matureProviders.lowBalance') }}</p>
        <p v-if="p.last_error" class="break-words border-l-2 border-red-500 py-1 pl-3 text-sm text-red-600 dark:text-red-400">{{ p.last_error }}</p>
        <p v-if="p.notes" class="break-words text-sm text-gray-500">{{ p.notes }}</p>
        <ProviderPricingCheck :key="p.revision" :provider-id="p.id" :revision="p.revision" :disabled="busy !== null || saving" />
        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-gray-500"><span>{{ p.site_type }}</span><span>{{ t('matureProviders.cost') }}: {{ p.cost_multiplier ?? t('matureProviders.unknown') }}</span><span>{{ t('matureProviders.observed') }}: {{ p.observed_at ? new Date(p.observed_at).toLocaleString() : t('matureProviders.never') }}</span></div>
      </article>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-3 text-sm"><span class="tabular-nums text-ink-muted">{{ t('matureProviders.total') }}: {{ total }} · {{ t('matureProviders.page') }} {{ page }}</span><div class="flex flex-wrap gap-2"><button class="btn btn-ghost" :disabled="loading || page <= 1" @click="changePage(-1)">{{ t('matureProviders.previous') }}</button><button class="btn btn-ghost" :disabled="loading || page * pageSize >= total" @click="changePage(1)">{{ t('matureProviders.next') }}</button></div></div>
    <BaseDialog :show="formOpen" :title="t(editID == null ? 'matureProviders.add' : 'matureProviders.edit')" width="wide" :pending="saving" @close="close">
        <form :id="formID" data-testid="provider-save" class="provider-editor min-w-0 space-y-4" @submit.prevent="save">
          <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
          <div class="grid gap-3 sm:grid-cols-2">
            <label class="text-sm">{{ t('matureProviders.name') }}<input v-model="draft.name" data-testid="provider-name" required maxlength="120" class="input mt-1 w-full" /></label>
            <div class="text-sm">{{ t('matureProviders.siteType') }}<Select v-model="draft.site_type" class="mt-1" :aria-label="t('matureProviders.siteType')" :options="[{ value: 'sub2api', label: 'Sub2API' }, { value: 'newapi', label: 'New API' }]" /></div>
          </div>
          <label class="block text-sm">{{ t('matureProviders.url') }}<input v-model="draft.base_url" data-testid="provider-url" type="url" required placeholder="https://provider.example.com" class="input mt-1 w-full" /></label>
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="text-sm">{{ t('matureProviders.authMode') }}<Select v-model="draft.auth_mode" class="mt-1" :aria-label="t('matureProviders.authMode')" :options="authModeOptions" /></div>
            <label v-if="draft.auth_mode === 'password'" class="text-sm">{{ t('matureProviders.account') }}<input v-model="draft.account" autocomplete="off" maxlength="320" class="input mt-1 w-full" /></label>
            <label v-if="draft.site_type === 'newapi' && draft.auth_mode === 'token'" class="text-sm">{{ t('matureProviders.userID') }}<input v-model="draft.user_id" maxlength="128" class="input mt-1 w-full" /></label>
          </div>
          <label class="block text-sm">{{ t(draft.auth_mode === 'password' ? 'matureProviders.password' : 'matureProviders.token') }}<input v-model="credential" type="password" autocomplete="new-password" :placeholder="t(editID == null ? 'matureProviders.optionalCredential' : 'matureProviders.keepCredential')" class="input mt-1 w-full" /></label>
          <label v-if="draft.auth_mode === 'token' && draft.site_type === 'sub2api'" class="block text-sm">{{ t('matureProviders.refreshToken') }}<input v-model="refreshToken" type="password" autocomplete="new-password" class="input mt-1 w-full" /></label>
          <p class="text-xs text-gray-500">{{ t('matureProviders.credentialNote') }}</p>
          <div class="grid gap-3 sm:grid-cols-2">
            <label class="text-sm">{{ t('matureProviders.cost') }}<input v-model="cost" type="number" min="0" max="1000000000" step="any" class="input mt-1 w-full" /></label>
            <label class="text-sm">{{ t('matureProviders.threshold') }}<input v-model="threshold" type="number" min="0" max="1000000000" step="any" class="input mt-1 w-full" /></label>
          </div>
          <label class="block text-sm">{{ t('matureProviders.refreshInterval') }}<input v-model.number="draft.refresh_interval_seconds" type="number" min="0" max="86400" step="1" class="input mt-1 w-full" /></label>
          <p class="text-xs text-gray-500">{{ t('matureProviders.refreshIntervalNote') }}</p>
          <p class="text-xs text-gray-500">{{ t('matureProviders.costNote') }}</p>
          <label class="flex min-h-11 cursor-pointer items-center gap-2 text-sm"><input v-model="draft.suppress_low_balance_alert" type="checkbox" class="h-4 w-4 shrink-0 rounded border-line-strong text-primary-600 focus:ring-primary-500" />{{ t('matureProviders.suppress') }}</label>
          <label class="block text-sm">{{ t('matureProviders.notes') }}<textarea v-model="draft.notes" maxlength="1000" rows="2" class="input mt-1 w-full" /></label>
        </form>
      <template #footer>
        <button type="button" class="btn btn-ghost" :disabled="saving" @click="close">{{ t('matureProviders.cancel') }}</button>
        <button type="submit" :form="formID" class="btn btn-primary" :disabled="saving">{{ t('matureProviders.save') }}</button>
      </template>
    </BaseDialog>
    <BaseDialog :show="!!deleting" :title="t('matureProviders.remove')" width="narrow" :pending="busy !== null" @close="deleting = null">
      <p class="mb-3 break-words font-medium">{{ deleting?.name }}</p>
      <p class="text-sm">{{ t('matureProviders.deleteNote') }}</p>
      <template #footer><button type="button" class="btn btn-ghost" :disabled="busy !== null" @click="deleting = null">{{ t('matureProviders.cancel') }}</button><button type="button" class="btn btn-danger" :disabled="busy !== null" @click="remove">{{ t('matureProviders.confirmDelete') }}</button></template>
    </BaseDialog>
  </section>
</template>
<script setup lang="ts">
import { computed, getCurrentInstance, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ProviderPricingCheck from './ProviderPricingCheck.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import { listProviders, saveProvider, refreshProvider, deleteProvider, type MatureProvider, type ProviderInput } from '@/api/admin/matureProviders'
const props = defineProps<{ passive?: boolean }>()
const emit = defineEmits<{ changed: [] }>()
const { t } = useI18n()
const formID = `provider-save-${getCurrentInstance()?.uid ?? 0}`
const providers = ref<MatureProvider[]>([]), total = ref(0), page = ref(1), pageSize = 20
const query = ref(''), status = ref(''), loading = ref(false), error = ref(''), busy = ref<number | null>(null)
const states = ['unknown', 'connected', 'disconnected'] as const
const statusOptions = computed(() => [{ value: '', label: t('matureProviders.allStatuses') }, ...states.map(value => ({ value, label: t(`matureProviders.${value}`) }))])
const authModeOptions = computed(() => [{ value: 'token', label: t('matureProviders.token') }, { value: 'password', label: t('matureProviders.passwordMode') }])
const metrics = ['balance', 'today_spend', 'total_spend', 'total_recharge'] as const
const formOpen = ref(false), editID = ref<number | null>(null), saving = ref(false), deleting = ref<MatureProvider | null>(null)
const defaults = (): ProviderInput => ({ refresh_interval_seconds: 0, name: '', site_type: 'sub2api', base_url: '', notes: '', cost_multiplier: null, low_balance_threshold: null, suppress_low_balance_alert: false, auth_mode: 'token', account: '', user_id: '' })
const draft = ref<ProviderInput>(defaults()), credential = ref(''), refreshToken = ref(''), cost = ref<string | number>(''), threshold = ref<string | number>('')
let controller: AbortController | undefined, generation = 0, alive = true
const refreshed = new Set<number>()
function amount(p: MatureProvider, field: typeof metrics[number]) {
  const value = p.metrics[field]
  return value == null || !Number.isFinite(value) ? t('matureProviders.unknown') : `${p.metrics.currency || t('matureProviders.currencyUnknown')} ${value.toLocaleString(undefined, { maximumFractionDigits: 6 })}`
}
function lowBalance(p: MatureProvider) { return p.status === 'connected' && !p.suppress_low_balance_alert && p.low_balance_threshold != null && p.metrics.balance != null && p.metrics.balance < p.low_balance_threshold }
function message(e: unknown) { return t((e as { status?: number })?.status === 409 ? 'matureProviders.conflict' : 'matureProviders.failed') }
async function refreshVisible(items: MatureProvider[], current: number) {
  if (props.passive || formOpen.value || current !== generation) return
  const pending = items.filter(p => p.has_credential && !refreshed.has(p.id))
  if (!pending.length) return
  for (const provider of pending) {
    refreshed.add(provider.id)
    if (!alive || formOpen.value || current !== generation) return
    try { await refreshProvider(provider) } catch { /* keep the last saved card */ }
  }
  if (alive && !formOpen.value && current === generation) await load()
}
async function load() {
  controller?.abort(); controller = new AbortController(); const current = ++generation; loading.value = true
  try {
    const result = await listProviders({ search: query.value, status: status.value, page: page.value, page_size: pageSize }, controller.signal)
    if (alive && current === generation) { providers.value = result.items; total.value = result.total; await refreshVisible(result.items, current) }
  }
  catch (e) { if (alive && current === generation) error.value = message(e) }
  finally { if (alive && current === generation) loading.value = false }
}
function search() { page.value = 1; error.value = ''; void load() }
function changePage(delta: number) { page.value += delta; error.value = ''; void load() }
function edit(p?: MatureProvider) {
  error.value = ''; editID.value = p?.id ?? null
  draft.value = p ? { refresh_interval_seconds: p.refresh_interval_seconds || 0, name: p.name, site_type: p.site_type, base_url: p.base_url, notes: p.notes, cost_multiplier: p.cost_multiplier, low_balance_threshold: p.low_balance_threshold, suppress_low_balance_alert: p.suppress_low_balance_alert ?? false, auth_mode: p.auth_mode || 'token', account: p.account || '', user_id: p.user_id || '', revision: p.revision } : defaults()
  credential.value = ''; refreshToken.value = ''; cost.value = p?.cost_multiplier ?? ''; threshold.value = p?.low_balance_threshold ?? ''; formOpen.value = true
}
function close() { if (saving.value) return; formOpen.value = false; credential.value = ''; refreshToken.value = ''; error.value = '' }
async function save() {
  if (saving.value) return
  saving.value = true; error.value = ''
  const input = { ...draft.value, cost_multiplier: cost.value === '' ? null : Number(cost.value), low_balance_threshold: threshold.value === '' ? null : Number(threshold.value) }
  if (credential.value) { if (input.auth_mode === 'password') input.password = credential.value; else input.access_token = credential.value }
  if (refreshToken.value && input.auth_mode === 'token' && input.site_type === 'sub2api') input.refresh_token = refreshToken.value
  try { await saveProvider(editID.value, input); formOpen.value = false; credential.value = ''; refreshToken.value = ''; await load(); emit('changed') }
  catch (e) { error.value = message(e) }
  finally { saving.value = false }
}
async function refresh(p: MatureProvider) {
  if (busy.value !== null) return
  busy.value = p.id; error.value = ''
  try { await refreshProvider(p); await load() } catch (e) { error.value = message(e) } finally { busy.value = null }
}
async function remove() {
  if (!deleting.value || busy.value !== null) return
  busy.value = deleting.value.id; error.value = ''
  try { await deleteProvider(deleting.value); deleting.value = null; await load(); emit('changed') } catch (e) { error.value = message(e); deleting.value = null } finally { busy.value = null }
}
onMounted(load)
onBeforeUnmount(() => { alive = false; generation++; controller?.abort(); credential.value = ''; refreshToken.value = '' })
</script>
<style scoped>
.provider-editor label { min-width: 0; }
.provider-editor .input { min-width: 0; }
</style>
