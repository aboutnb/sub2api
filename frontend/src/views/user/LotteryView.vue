<template>
  <AppLayout>
    <main class="lottery-page">
      <header class="page-heading"><div><h1>{{ t('lottery.title') }}</h1></div><button type="button" class="btn btn-ghost btn-icon" :aria-label="t('lottery.refresh')" :disabled="loading || drawing" @click="load"><Icon name="refresh" :class="{ 'animate-spin': loading }" /></button></header>
      <p v-if="error" role="alert" class="error-message">{{ error }}</p>
      <p v-if="loading && !pools.length" class="empty-state">{{ t('lottery.loading') }}</p>
      <p v-else-if="!pools.length" class="empty-state">{{ t('lottery.empty') }}</p>
      <template v-else-if="pool">
        <nav v-if="pools.length > 1" class="pool-tabs" :aria-label="t('lottery.pools')"><button v-for="item in pools" :key="item.id" type="button" class="btn btn-ghost" :aria-pressed="item.id === pool.id" :disabled="drawing || loading" @click="selectPool(item.id)">{{ item.name }} <span>{{ item.available }}</span></button></nav>
        <section class="lottery-stage">
          <div class="hero-copy"><p class="hero-title">{{ t('lottery.heroFirst') }}<br>{{ t('lottery.heroSecond') }}</p><h2>{{ pool.name }}</h2><p class="rule-text">{{ ruleText }}</p><div class="ticket-count"><strong>{{ pool.available }}</strong><div><span>{{ t('lottery.available') }}</span><small>{{ t('lottery.onePerDraw') }}</small></div></div><div v-if="pool.mode === 'cumulative'" class="recharge-progress"><div><span>{{ t('lottery.progress') }}</span><span>{{ money(pool.progress) }} / {{ money(pool.threshold) }}</span></div><progress :aria-label="t('lottery.progress')" :value="pool.progress" :max="pool.threshold" /></div></div>
          <div class="wheel-panel"><RechargeWheel :key="pool.id" ref="wheel" :prizes="pool.prizes" :busy="drawing" :disabled="!canDraw" @draw="draw" /><p class="wheel-hint">{{ pool.inventory?.free === 0 && pool.available < 1 ? t('lottery.stockEmpty') : !pool.grant_enabled && pool.available < 1 ? t('lottery.readonly') : !pool.draw_enabled ? t('lottery.paused') : pool.available < 1 ? t('lottery.noTickets') : !pool.prizes.some(prize => prize.available) ? t('lottery.noPrizes') : t('lottery.centerHint') }}</p><div v-if="result" role="status" class="draw-result"><span>{{ t('lottery.result') }}</span><strong>{{ result.prize?.name }}</strong><p v-if="result.prize?.text">{{ result.prize.text }}</p></div></div>
          <div class="steps"><span><b>1</b>{{ t('lottery.stepRecharge') }}</span><span><b>2</b>{{ t('lottery.stepDraw') }}</span><span><b>3</b>{{ t('lottery.stepResult') }}</span></div>
        </section>
      </template>
      <section v-if="pool || page?.total || recordsFailed" class="records">
        <header>
          <h2>{{ t('lottery.records') }}</h2>
          <span class="mr-auto">{{ page?.total ?? 0 }}</span>
          <button v-if="pool" class="btn btn-ghost btn-sm" type="button" :aria-pressed="allPools" @click="toggleHistory">
            {{ t(allPools ? 'lottery.currentPool' : 'lottery.allPools') }}
          </button>
        </header>
        <p v-if="recordsFailed" role="alert" class="error-message">{{ t('lottery.recordsFailed') }}</p>
        <p v-else-if="recordsLoading" class="empty-state">{{ t('common.loading') }}</p>
        <p v-else-if="!page?.items.length" class="empty-state">{{ t('lottery.noRecords') }}</p>
        <ul v-else>
          <li v-for="record in page.items" :key="record.id">
            <span class="min-w-0 [overflow-wrap:anywhere]">
              <small v-if="(allPools || !pool) && record.prize?.pool_name" class="block text-ink-muted">{{ record.prize.pool_name }}</small>
              <span class="whitespace-pre-wrap">{{ record.prize?.name }} {{ record.prize?.text }}</span>
            </span>
            <time>{{ formatDate(record.created_at) }}</time>
          </li>
        </ul>
        <Pagination v-if="page && page.total > page.page_size" :page="page.page" :page-size="page.page_size"
          :total="page.total" :show-page-size-selector="false" @update:page="loadRecords" />
      </section>
    </main>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import RechargeWheel from '@/components/lottery/RechargeWheel.vue'
import Pagination from '@/components/common/Pagination.vue'
import { useLotteryHistory } from '@/composables/useLotteryHistory'
import { lotteryAPI, type LotteryDraw, type LotteryPool } from '@/api/lottery'
const { t, locale } = useI18n()
const auth = useAuthStore()
const wheel = ref<InstanceType<typeof RechargeWheel> | null>(null)
const pools = ref<LotteryPool[]>([])
const selectedID = ref<number | null>(null)
const result = ref<LotteryDraw | null>(null)
const loading = ref(false)
const drawing = ref(false)
const error = ref('')
const pool = computed(() => pools.value.find(item => item.id === selectedID.value) ?? pools.value[0])
const allPools = ref(false)
const { page, recordsFailed, recordsLoading, loadRecords } = useLotteryHistory<LotteryDraw>(
  number => lotteryAPI.records(number, allPools.value ? undefined : pool.value?.id),
)
function toggleHistory() {
  allPools.value = !allPools.value
  void loadRecords()
}
const canDraw = computed(() => !loading.value && !drawing.value && !!pool.value?.draw_enabled && pool.value.available > 0 && pool.value.prizes.some(prize => prize.available))
const ruleText = computed(() => !pool.value?.grant_enabled ? t('lottery.readonly') : pool.value.mode === 'cumulative' ? t('lottery.cumulativeRule', { amount: money(pool.value.threshold) }) : t('lottery.singleRule', { amount: money(pool.value?.threshold ?? 0) }))
function money(value: number): string { return `$${new Intl.NumberFormat(locale.value, { minimumFractionDigits: 2, maximumFractionDigits: 8 }).format(value)}` }
function formatDate(value: string): string { return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) }
async function load() {
  loading.value = true; error.value = ''
  try {
    pools.value = await lotteryAPI.pools()
    if (!pools.value.some(item => item.id === selectedID.value)) {
      selectedID.value = pools.value[0]?.id ?? null
      result.value = null
    }
    await loadRecords()
  } catch { error.value = t('lottery.loadFailed') } finally { loading.value = false }
}
async function selectPool(id: number) {
  if (drawing.value || loading.value || pool.value?.id === id) return
  selectedID.value = id
  allPools.value = false
  error.value = ''
  result.value = null
  await loadRecords()
}
async function draw() {
  if (!pool.value || !canDraw.value) return
  drawing.value = true; error.value = ''; result.value = null
  try {
    const outcome = await lotteryAPI.draw(pool.value.id)
    // Preserve the original segments until the server-selected result is revealed.
    await wheel.value?.spinTo(outcome.prize.id)
    result.value = outcome
    if (outcome.prize.kind === 'balance') void auth.refreshUser().catch(() => undefined)
    await load()
  } catch { error.value = t('lottery.drawFailed') } finally { drawing.value = false }
}
onMounted(load)
</script>
<style scoped>
.lottery-page { max-width:1100px; margin:auto; color:var(--av-color-text-strong); }.page-heading { display:flex; justify-content:space-between; align-items:center; gap:20px; margin-bottom:24px; }h1 { font-size:28px; font-weight:750; letter-spacing:-.6px; }
.pool-tabs { display:flex; flex-wrap:wrap; gap:4px; margin-bottom:18px; }.pool-tabs span { font-variant-numeric:tabular-nums; }
.lottery-stage { display:grid; grid-template-columns:minmax(0,.9fr) minmax(0,1.1fr); border-radius:18px; overflow:hidden; }.hero-copy { padding:40px 12px 40px 38px; align-self:center; min-width:0; }.hero-title { font-size:clamp(26px,3vw,38px); font-weight:750; line-height:1.45; letter-spacing:-.8px; margin:18px 0 22px; }.hero-copy h2 { font-size:17px; font-weight:650; overflow-wrap:anywhere; }.rule-text { font-size:13px; color:var(--av-color-text-muted); line-height:1.9; margin:8px 0 24px; }.ticket-count { display:flex; gap:14px; align-items:center; border-top:1px solid var(--av-color-border-default); padding-top:20px; }.ticket-count strong { font-size:40px; line-height:1.2; color:var(--av-color-brand-primary); font-variant-numeric:tabular-nums; }.ticket-count span,.ticket-count small { display:block; font-size:12px; color:var(--av-color-text-muted); }.recharge-progress { margin-top:20px; font-size:11px; color:var(--av-color-text-muted); }.recharge-progress div { display:flex; flex-wrap:wrap; justify-content:space-between; gap:8px; }progress { width:100%; height:7px; accent-color:var(--av-color-brand-primary); }
.wheel-panel { padding:36px 28px 28px 14px; min-width:0; align-self:center; }.wheel-hint { text-align:center; font-size:12px; color:var(--av-color-text-muted); margin-top:16px; }.steps { grid-column:1/-1; display:flex; justify-content:center; flex-wrap:wrap; gap:24px; padding:17px; border-top:1px solid var(--av-color-border-default); background:rgb(255 255 255 / .5); color:var(--av-color-text-muted); font-size:12px; }.steps span { display:flex; align-items:center; gap:7px; }.steps b { display:grid; place-items:center; width:20px; height:20px; border:1px solid var(--av-color-border-default); border-radius:50%; color:var(--av-color-brand-primary); font-size:11px; }
.records { margin-top:28px; }.records header { display:flex; flex-wrap:wrap; gap:8px; align-items:center; }.records h2 { font-size:16px; font-weight:650; }.records header>span { font-size:12px; color:var(--av-color-text-muted); }.records li { display:flex; justify-content:space-between; flex-wrap:wrap; gap:8px; padding:15px 0; border-bottom:1px solid var(--av-color-border-default); font-size:14px; overflow-wrap:anywhere; }.records time { font-size:12px; color:var(--av-color-text-muted); }.empty-state { padding:30px 20px; text-align:center; border:1px dashed var(--av-color-border-default); border-radius:12px; margin-top:14px; font-size:13px; color:var(--av-color-text-muted); background:var(--av-color-bg-surface); }.error-message { padding:14px; border-radius:10px; background:var(--av-color-danger-soft); color:var(--av-color-danger); margin-bottom:16px; font-size:14px; }.draw-result { margin-top:18px; padding:14px 18px; border-radius:12px; background:var(--av-color-bg-surface); border:1px solid var(--av-color-border-default); overflow-wrap:anywhere; }.draw-result span { display:block; font-size:11px; color:var(--av-color-brand-primary); margin-bottom:4px; }.draw-result strong { font-size:16px; }.draw-result p { font-size:13px; margin-top:6px; }
.lottery-stage {
  --lottery-rim:var(--av-color-brand-primary);
  --lottery-sector-mint:var(--av-color-brand-primary-soft);
  --lottery-sector-coral:var(--av-color-action-soft);
  background:var(--av-color-brand-primary-soft);
  border:0;
  box-shadow:none;
}
.hero-title { color:var(--lottery-rim); }
:global(.dark) .steps { background:var(--av-color-bg-surface); }
@media(max-width:767px) { .lottery-stage { grid-template-columns:1fr; }.hero-copy { padding:24px 24px 0; }.hero-title { margin:12px 0; font-size:28px; }.rule-text { margin-bottom:16px; }.ticket-count { padding-top:14px; }.ticket-count strong { font-size:32px; }.wheel-panel { padding:24px 18px; }.steps { gap:10px; font-size:10px; padding:14px 8px; }.steps span { gap:4px; }.steps b { width:16px; height:16px; font-size:9px; }h1 { font-size:24px; } }
</style>
