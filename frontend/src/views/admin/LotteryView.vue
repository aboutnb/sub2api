<template>
  <AppLayout>
    <main class="mx-auto min-w-0 max-w-7xl space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-4">
        <h1 class="text-2xl font-semibold text-ink-strong">{{ t('lottery.adminTitle') }}</h1>
        <button type="button" class="btn btn-ghost btn-icon" :aria-label="t('lottery.refresh')" :disabled="busy" @click="load"><Icon name="refresh" :class="{ 'animate-spin': loading }" /></button>
      </header>
      <p v-if="error" role="alert" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-800 dark:bg-red-950 dark:text-red-200">{{ error }}</p>
      <section class="flex flex-wrap items-center justify-between gap-4 pb-4">
        <div><h2 class="font-semibold text-ink-strong">{{ t('lottery.siteEnabled') }}</h2><p class="mt-1 text-sm text-ink-muted">{{ t(enabled ? 'lottery.siteEnabledNote' : 'lottery.siteDisabledNote') }}</p></div>
        <Toggle :model-value="enabled" :disabled="busy" :aria-label="t('lottery.siteEnabled')" @update:model-value="setEnabled" />
      </section>

      <section class="grid min-w-0 gap-6 xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div class="min-w-0">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3"><h2 class="text-base font-semibold text-ink-strong">{{ t('lottery.pools') }}</h2><button type="button" class="btn btn-ghost btn-sm gap-2" :disabled="busy" @click="newPool"><Icon name="plus" size="sm" />{{ t('lottery.addPool') }}</button></div>
          <p v-if="!pools.length" class="py-6 text-sm text-ink-muted">{{ t('lottery.empty') }}</p>
          <div v-for="pool in pools" :key="pool.id" class="border-b border-line py-4 last:border-b-0">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <button type="button" class="selection-row flex-1" :disabled="busy" :aria-pressed="selectedPool?.id === pool.id" @click="selectedID = pool.id">
                <span class="block break-words font-semibold text-ink-strong">{{ pool.name }}</span>
                <span class="mt-2 grid grid-cols-2 gap-x-4 gap-y-2 text-xs text-ink-muted">
                  <span>{{ t(pool.mode === 'single' ? 'lottery.singleMode' : 'lottery.cumulativeMode') }} · <span class="tabular-nums">${{ money(pool.threshold) }}</span></span>
                  <span>{{ t('lottery.prizeCount', { count: pool.prizes.length }) }}</span>
                  <span>{{ t(pool.grant_enabled ? 'lottery.grantEnabled' : 'lottery.grantDisabled') }}</span>
                  <span>{{ t(pool.draw_enabled ? 'lottery.drawEnabled' : 'lottery.drawDisabled') }}</span>
                </span>
              </button>
              <div class="flex shrink-0 gap-1"><button type="button" class="btn btn-ghost btn-icon btn-sm" :disabled="busy" :aria-label="t('lottery.editPool')" :title="t('lottery.editPool')" @click="editPool(pool)"><Icon name="edit" /></button><button type="button" class="btn btn-ghost btn-icon text-danger" :disabled="busy" :aria-label="t('lottery.deletePool')" :title="t('lottery.deletePool')" @click="removePool(pool)"><Icon name="trash" /></button></div>
            </div>
          </div>

          <form v-if="poolForm" class="query-controls mt-5 space-y-4 border-t border-line pt-4" @submit.prevent="savePool">
            <fieldset :disabled="busy" class="min-w-0 space-y-4" :aria-busy="busy || undefined">
            <h3 class="font-semibold text-ink-strong">{{ poolForm.id ? t('lottery.editPool') : t('lottery.addPool') }}</h3>
            <p v-if="!poolForm.id" class="text-sm text-ink-muted">{{ t('lottery.configureFirst') }}</p>
            <p v-else-if="ruleLocked" class="text-sm text-ink-muted">{{ t('lottery.ruleLocked') }}</p>
            <label class="block text-sm">{{ t('lottery.poolName') }}<input v-model.trim="poolForm.name" class="input mt-1 w-full" required maxlength="100" /></label>
            <div class="grid gap-3 sm:grid-cols-2">
              <div class="text-sm"><label for="lottery-pool-mode">{{ t('lottery.poolMode') }}</label><Select id="lottery-pool-mode" v-model="poolForm.mode" class="mt-1" :options="poolModeOptions" :aria-label="t('lottery.poolMode')" :disabled="busy || ruleLocked" /></div>
              <label class="block text-sm">{{ t('lottery.threshold') }}<input v-model.number="poolForm.threshold" class="input mt-1 w-full" type="number" :disabled="ruleLocked" min="0.01" max="1000000000" step="0.00000001" required /></label>
              <label class="block text-sm">{{ t('lottery.sortOrder') }}<input v-model.number="poolForm.sort_order" class="input mt-1 w-full" type="number" step="1" required /></label>
              <div class="col-span-full grid gap-3 sm:grid-cols-2">
                <div class="flex items-center justify-between gap-3 text-sm"><span>{{ t('lottery.grantEnabled') }}</span><Toggle v-model="poolForm.grant_enabled" :aria-label="t('lottery.grantEnabled')" :disabled="busy || !poolForm.id" /></div>
                <div class="flex items-center justify-between gap-3 text-sm"><span>{{ t('lottery.drawEnabled') }}</span><Toggle v-model="poolForm.draw_enabled" :aria-label="t('lottery.drawEnabled')" :disabled="busy || !poolForm.id" /></div>
              </div>
            </div>
            <div class="flex gap-2"><button class="btn btn-primary" :disabled="busy">{{ t('common.save') }}</button><button class="btn btn-ghost" type="button" @click="poolForm = null">{{ t('common.cancel') }}</button></div>
            </fieldset>
          </form>
        </div>

        <aside v-if="selectedPool" class="min-w-0 border-t border-line pt-4 xl:border-t-0 xl:pl-6 xl:pt-0 [overflow-wrap:anywhere]">
          <div class="flex items-center justify-between gap-2"><h2 class="break-words font-semibold text-ink-strong">{{ selectedPool.name }} · {{ t('lottery.prizes') }}</h2><button type="button" class="btn btn-ghost btn-icon btn-sm shrink-0" :disabled="busy" :aria-label="t('lottery.addPrize')" :title="t('lottery.addPrize')" @click="newPrize"><Icon name="plus" /></button></div>
          <p class="mt-2 text-xs text-ink-muted">{{ t('lottery.probabilityHint') }}</p>
          <ul class="mt-3 divide-y divide-line">
            <li v-for="prize in selectedPool.prizes" :key="prize.id" class="py-4">
              <div class="flex items-center justify-between gap-3">
                <div class="min-w-0"><p class="break-words text-sm font-medium text-ink-strong">{{ prize.name }}</p><p class="mt-1 text-xs text-ink-muted">{{ t(`lottery.${prize.kind}Prize`) }}</p></div>
                <div class="flex shrink-0 gap-1"><button type="button" class="btn btn-ghost btn-icon btn-sm" :disabled="busy" :aria-label="t('lottery.editPrize')" :title="t('lottery.editPrize')" @click="editPrize(prize)"><Icon name="edit" size="sm" /></button><button type="button" class="btn btn-ghost btn-icon text-danger" :disabled="busy" :aria-label="t('lottery.deletePrize')" :title="t('lottery.deletePrize')" @click="removePrize(prize)"><Icon name="trash" size="sm" /></button></div>
              </div>
              <dl class="mt-3 grid grid-cols-2 gap-3 text-xs">
                <div><dt class="text-ink-muted">{{ t('lottery.weight') }}</dt><dd class="mt-1 tabular-nums text-ink-strong">{{ prize.weight }}</dd></div>
                <div><dt class="text-ink-muted">{{ t('lottery.probability') }}</dt><dd class="mt-1 tabular-nums text-ink-strong">{{ prize.available ? formatProbability(prize.probability) : '—' }}</dd></div>
              </dl>
            </li>
          </ul>
          <form v-if="prizeForm" class="query-controls mt-4 space-y-3 border-t border-line pt-4" @submit.prevent="savePrize">
            <fieldset :disabled="busy" class="min-w-0 space-y-3" :aria-busy="busy || undefined">
            <h3 class="font-semibold text-ink-strong">{{ prizeForm.id ? t('lottery.editPrize') : t('lottery.addPrize') }}</h3>
            <p v-if="editingLimitedPrize" class="text-sm text-ink-muted">{{ t('lottery.unlimitedOnSave') }}</p>
            <label class="block text-sm">{{ t('lottery.prizeName') }}<input v-model.trim="prizeForm.name" class="input mt-1 w-full" required maxlength="100" /></label>
            <div class="grid gap-3 sm:grid-cols-2">
              <div class="text-sm"><label for="lottery-prize-kind">{{ t('lottery.prizeKind') }}</label><Select id="lottery-prize-kind" v-model="prizeForm.kind" class="mt-1" :options="prizeKindOptions" :aria-label="t('lottery.prizeKind')" :disabled="busy" /></div>
              <label class="block text-sm">{{ t('lottery.weight') }}<input v-model.number="prizeForm.weight" class="input mt-1 w-full" type="number" min="1" max="1000000" step="1" required /></label>
              <label v-if="prizeForm.kind === 'balance'" class="block text-sm">{{ t('lottery.amount') }}<input v-model.number="prizeForm.amount" class="input mt-1 w-full" type="number" min="0.00000001" max="1000000000" step="0.00000001" required /></label>
              <label v-if="prizeForm.kind === 'subscription'" class="block text-sm">{{ t('lottery.planId') }}<input v-model.number="prizeForm.plan_id" class="input mt-1 w-full" type="number" min="1" step="1" required /></label>
              <div class="col-span-full flex items-center justify-between gap-3 text-sm"><span>{{ t('lottery.prizeEnabled') }}</span><Toggle v-model="prizeForm.enabled" :aria-label="t('lottery.prizeEnabled')" :disabled="busy" /></div>
            </div>
            <label v-if="prizeForm.kind === 'text'" class="block text-sm">{{ t('lottery.textPrizeValue') }}<textarea v-model="prizeForm.text" class="input mt-1 w-full" rows="3" maxlength="4000" required /></label>
            <div class="flex gap-2"><button class="btn btn-primary" :disabled="busy">{{ t('common.save') }}</button><button class="btn btn-ghost" type="button" @click="prizeForm = null">{{ t('common.cancel') }}</button></div>
            </fieldset>
          </form>
        </aside>
      </section>

      <section class="border-t border-line pt-5">
        <div class="flex flex-wrap gap-1" :aria-label="t('lottery.records')" role="group">
          <button v-for="tab in recordTabs" :key="tab.value" type="button" class="btn btn-ghost" :aria-pressed="recordTab === tab.value" @click="recordTab = tab.value">{{ t(tab.label) }}</button>
        </div>
        <p v-if="recordsFailed" role="alert" class="py-4 text-sm text-danger">{{ t('lottery.recordsFailed') }}</p>
        <p v-else-if="recordsLoading" class="py-4 text-sm text-ink-muted">{{ t('common.loading') }}</p>
        <p v-else-if="!page?.items.length" class="py-8 text-center text-sm text-ink-muted">{{ t('lottery.noRecords') }}</p>
        <template v-else>
          <ul class="mt-3 divide-y divide-line md:hidden">
            <li v-for="row in page.items" :key="`${recordTab}-${row.id}`" class="space-y-2 py-4 text-sm">
              <p class="font-medium text-ink-strong [overflow-wrap:anywhere]">{{ recordDetail(row) }}</p>
              <dl class="flex flex-wrap gap-x-5 gap-y-1 text-xs text-ink-muted">
                <div class="flex gap-2"><dt>{{ t('lottery.userId') }}</dt><dd class="tabular-nums">{{ row.user_id }}</dd></div>
                <div class="flex gap-2"><dt>{{ t('lottery.poolId') }}</dt><dd class="tabular-nums">{{ row.pool_id }}</dd></div>
              </dl>
              <time :datetime="row.created_at" class="block text-xs text-ink-muted">{{ formatDate(row.created_at) }}</time>
            </li>
          </ul>
          <div class="mt-3 hidden overflow-x-auto md:block"><table class="w-full text-left text-sm"><thead class="border-b border-line text-xs text-ink-muted"><tr><th class="py-2">{{ t('lottery.userId') }}</th><th>{{ t('lottery.poolId') }}</th><th>{{ t('lottery.detail') }}</th><th>{{ t('lottery.date') }}</th></tr></thead><tbody><tr v-for="row in page.items" :key="`${recordTab}-${row.id}`" class="border-b border-line"><td class="py-3 pr-4 tabular-nums">{{ row.user_id }}</td><td class="pr-4">{{ row.pool_id }}</td><td class="max-w-sm py-3 pr-4 [overflow-wrap:anywhere]">{{ recordDetail(row) }}</td><td class="py-3">{{ formatDate(row.created_at) }}</td></tr></tbody></table></div>
        </template>
        <Pagination v-if="page && page.total > page.page_size" :page="page.page" :page-size="page.page_size"
          :total="page.total" :show-page-size-selector="false" @update:page="loadRecords" />
      </section>
      <ConfirmDialog :show="!!deleting" :title="t(deleting?.kind === 'pool' ? 'lottery.deletePool' : 'lottery.deletePrize')" :message="deleteMessage" :pending="saving" danger @confirm="confirmDelete" @cancel="cancelDelete" />
    </main>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import { useLotteryHistory } from '@/composables/useLotteryHistory'
import { adminLotteryAPI, type LotteryDraw, type LotteryLedger, type LotteryPool, type LotteryPoolInput, type LotteryPrizeInput, type LotteryPrize } from '@/api/lottery'

const { t, locale } = useI18n()
const poolModeOptions = computed(() => [
  { value: 'single', label: t('lottery.singleMode') },
  { value: 'cumulative', label: t('lottery.cumulativeMode') },
])
const prizeKindOptions = computed(() => ['balance', 'subscription', 'text'].map(value => ({ value, label: t(`lottery.${value}Prize`) })))
const pools = ref<LotteryPool[]>([])
const selectedID = ref<number | null>(null)
const selectedPool = computed(() => pools.value.find(item => item.id === selectedID.value) ?? pools.value[0])
const enabled = ref(false)
const loading = ref(false)
const saving = ref(false)
const busy = computed(() => saving.value || loading.value)
const error = ref('')
const deleting = ref<{ kind: 'pool' | 'prize'; id: number; poolID: number; name: string } | null>(null)
const deleteMessage = computed(() => deleting.value ? t(deleting.value.kind === 'pool' ? 'lottery.confirmDeletePool' : 'lottery.confirmDeletePrize', { name: deleting.value.name }) : '')
const recordTab = ref<'draws' | 'ledger'>('draws')
const recordTabs = [{ value: 'draws', label: 'lottery.records' }, { value: 'ledger', label: 'lottery.ledger' }] as const
const { page, recordsFailed, recordsLoading, loadRecords } = useLotteryHistory<LotteryDraw | LotteryLedger>(
  number => recordTab.value === 'draws' ? adminLotteryAPI.records(number) : adminLotteryAPI.ledger(number),
)
watch(recordTab, () => loadRecords())
function recordDetail(row: LotteryDraw | LotteryLedger) {
  if ('prize' in row) return row.prize?.name
  return `${row.action} ${row.ticket_delta} · $${row.amount} · ${row.source_type} #${row.source_id}`
}
const poolForm = ref<(LotteryPoolInput & { id: number | null }) | null>(null)
const prizeForm = ref<(LotteryPrizeInput & { id: number | null }) | null>(null)
const editingLimitedPrize = computed(() => selectedPool.value?.prizes.some(p => p.id === prizeForm.value?.id && p.stock >= 0))
const ruleLocked = computed(() => !!poolForm.value?.id && !!selectedPool.value?.rule_locked)
watch(() => selectedPool.value?.id, id => {
  if (poolForm.value?.id && poolForm.value.id !== id) poolForm.value = null
  prizeForm.value = null
})
function money(value: number) { return new Intl.NumberFormat(locale.value, { minimumFractionDigits: 2, maximumFractionDigits: 8 }).format(value) }
function formatProbability(value: number) { return new Intl.NumberFormat(locale.value, { style: 'percent', minimumFractionDigits: 2, maximumFractionDigits: 8 }).format(value) }
function formatDate(value: string) { return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) }
const errorKeys: Record<string, string> = {
  LOTTERY_RESERVED: 'lottery.stockError',
  LOTTERY_CONFIGURE_FIRST: 'lottery.configureFirst',
  LOTTERY_EMPTY: 'lottery.availablePrizeRequired',
  LOTTERY_RULE_LOCKED: 'lottery.ruleLocked',
  LOTTERY_PRIZE_CHANGED: 'lottery.prizeChanged',
}
function writeError(err: unknown) {
  const detail = err as { reason?: string; message?: string } | null
  const key = detail?.reason && errorKeys[detail.reason]
  error.value = key ? t(key) : detail?.message || t('lottery.operationFailed')
}
async function load() {
  loading.value = true; error.value = ''
  try {
    const [setting, data] = await Promise.all([adminLotteryAPI.settings(), adminLotteryAPI.pools()])
    enabled.value = setting.enabled
    pools.value = data
    if (!data.some(p => p.id === selectedID.value)) selectedID.value = data[0]?.id ?? null
    await loadRecords()
  } catch (err) { writeError(err) } finally { loading.value = false }
}
function newPool() { if (busy.value || deleting.value) return; poolForm.value = { id: null, name: '', mode: 'single', threshold: 10, grant_enabled: false, draw_enabled: false, sort_order: 0 } }
function editPool(pool: LotteryPool) { if (busy.value || deleting.value) return; poolForm.value = { id: pool.id, name: pool.name, mode: pool.mode, threshold: pool.threshold, grant_enabled: pool.grant_enabled, draw_enabled: pool.draw_enabled, sort_order: pool.sort_order }; selectedID.value = pool.id }
async function savePool() { if (busy.value || deleting.value || !poolForm.value) return; saving.value = true; error.value = ''; try { const { id, ...input } = poolForm.value; const saved = await adminLotteryAPI.savePool(id, input); selectedID.value = saved.id; poolForm.value = null; await load() } catch (err) { writeError(err) } finally { saving.value = false } }
function removePool(pool: LotteryPool) { if (!busy.value && !deleting.value) deleting.value = { kind: 'pool', id: pool.id, poolID: pool.id, name: pool.name } }
function newPrize() { if (busy.value || deleting.value || !selectedPool.value) return; prizeForm.value = { id: null, name: '', kind: 'balance', weight: 1, enabled: true, sort_order: 0, amount: 0, plan_id: 0, text: '' } }
function editPrize(prize: LotteryPrize) { if (busy.value || deleting.value) return; prizeForm.value = { id: prize.id, name: prize.name, kind: prize.kind, weight: prize.weight, enabled: prize.enabled, sort_order: prize.sort_order, amount: prize.amount, plan_id: prize.plan_id, text: prize.text ?? '', updated_at: prize.updated_at } }
async function savePrize() {
  if (busy.value || deleting.value || !selectedPool.value || !prizeForm.value) return
  saving.value = true
  error.value = ''
  try {
    const { id, ...input } = prizeForm.value
    if (input.kind !== 'balance') input.amount = 0
    if (input.kind !== 'subscription') input.plan_id = 0
    if (input.kind !== 'text') input.text = ''
    await adminLotteryAPI.savePrize(selectedPool.value.id, id, input)
    prizeForm.value = null
    await load()
  } catch (err) { writeError(err) } finally { saving.value = false }
}
function removePrize(prize: LotteryPrize) { if (selectedPool.value && !busy.value && !deleting.value) deleting.value = { kind: 'prize', id: prize.id, poolID: selectedPool.value.id, name: prize.name } }
function cancelDelete() { if (!saving.value) deleting.value = null }
async function confirmDelete() {
  const target = deleting.value
  if (!target || saving.value) return
  saving.value = true; error.value = ''
  try {
    if (target.kind === 'pool') await adminLotteryAPI.deletePool(target.id)
    else await adminLotteryAPI.deletePrize(target.poolID, target.id)
    if (poolForm.value?.id === target.id && target.kind === 'pool') poolForm.value = null
    if (prizeForm.value?.id === target.id && target.kind === 'prize' && selectedPool.value?.id === target.poolID) prizeForm.value = null
    await load()
  } catch (err) { writeError(err) } finally { saving.value = false; deleting.value = null }
}
async function setEnabled(value: boolean) {
  if (busy.value || deleting.value) return
  saving.value = true
  error.value = ''
  try {
    enabled.value = (await adminLotteryAPI.saveSettings(value)).enabled
    await useAppStore().fetchPublicSettings(true).catch(() => null)
  } catch (err) { writeError(err) } finally { saving.value = false }
}
onMounted(load)
</script>

