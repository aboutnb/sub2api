<template>
  <section class="space-y-3 py-4">
    <header class="flex flex-wrap items-end justify-between gap-3">
    <h2 class="font-semibold">{{ t('matureProviders.costReport') }}</h2>
    <div class="flex min-w-0 flex-wrap items-end gap-2">
      <label class="min-w-0 space-y-1 text-xs">
        <span class="block text-ink-muted">{{ t('matureProviders.reportDate') }}</span>
        <input v-model="day" type="date" class="input w-full max-w-48" @change="resetReport" />
      </label>
      <button type="button" class="btn btn-ghost btn-sm" :disabled="loading || !day" :aria-busy="loading || undefined" @click="load">{{ t(loading ? 'common.loading' : 'matureProviders.refresh') }}</button>
    </div>
    </header>
    <p v-if="message" role="status" class="text-sm text-ink-muted">{{ message }}</p>
    <div v-if="varianceRows.length" class="border-l-2 border-amber-400 pl-3 text-sm text-amber-800 dark:text-amber-200" role="status">
      <p class="font-medium">{{ t('matureProviders.varianceWarning', { count: varianceRows.length }) }}</p>
      <p class="mt-1 text-xs">{{ t('matureProviders.varianceWarningHint') }}</p>
    </div>
    <div v-if="rows.length" class="overflow-x-auto rounded-lg focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500" role="region" :aria-label="t('matureProviders.costReport')" tabindex="0">
      <table class="supplier-cost-table w-full min-w-[680px] text-left text-sm">
        <caption class="sr-only">{{ t('matureProviders.costReport') }}</caption>
        <thead><tr><th v-for="(label, index) in labels" :key="label" scope="col" :class="{ 'text-right': index > 0 && index < 5 }">{{ t('matureProviders.'+label) }}</th></tr></thead>
        <tbody>
          <tr v-for="(r,i) in rows" :key="i" class="border-b border-line last:border-0">
            <td class="max-w-52 break-words font-medium">{{ r.supplier || '?' }}</td>
            <td class="text-right tabular-nums"><span class="cost-label">{{ t('matureProviders.channelBilled') }}</span>{{ r.billed }}</td>
            <td class="text-right tabular-nums"><span class="cost-label">{{ t('matureProviders.estimated') }}</span>{{ r.estimate ?? '?' }}</td>
            <td class="text-right tabular-nums"><span class="cost-label">{{ t('matureProviders.walletSpend') }}</span>{{ r.supplier_spend ?? '?' }} {{ r.currency }}</td>
            <td class="text-right tabular-nums"><span class="cost-label">{{ t('matureProviders.variance') }}</span>{{ r.supplier_variance ?? t('matureProviders.pending') }}</td>
            <td class="text-ink-muted"><span class="cost-label">{{ t('matureProviders.observed') }}</span>{{ r.observed_at ? new Date(r.observed_at).toLocaleString() : '?' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
const props = defineProps<{channel:number}>()
const { t } = useI18n()
const labels = ['name','channelBilled','estimated','walletSpend','variance','observed']
const day = ref(new Date(Date.now()+8*3600000).toISOString().slice(0,10))
const message = ref('')
const loading = ref(false)
let requestVersion = 0
function resetReport() {
  ++requestVersion
  loading.value = false
  rows.value = []
  message.value = ''
}
watch(() => props.channel, resetReport)
onBeforeUnmount(() => { ++requestVersion })
const rows = ref<{supplier:string;billed:string;estimate:string|null;supplier_spend:string|null;supplier_variance:string|null;currency:string|null;observed_at:string|null}[]>([])
const varianceRows = computed(() => rows.value.filter((row) => {
  if (row.supplier_variance == null || row.currency?.toUpperCase() !== 'USD') return false
  const variance = Number(row.supplier_variance)
  return Number.isFinite(variance) && Math.abs(variance) >= 0.000001
}))
async function load() {
  if (loading.value || !day.value) return
  const version = ++requestVersion
  const requested = day.value
  const channel = props.channel
  loading.value = true
  message.value = ''
  try {
    const {data} = await apiClient.get('/admin/channels/'+channel+'/supplier-costs',{params:{day:requested}})
    if (version !== requestVersion || requested !== day.value || channel !== props.channel) return
    rows.value=data
    message.value=rows.value.length ? '' : t('matureProviders.noUsage')
  } catch {
    if (version !== requestVersion || requested !== day.value || channel !== props.channel) return
    message.value=t('matureProviders.failed'); rows.value=[]
  } finally { if (version === requestVersion) loading.value = false }
}
</script>
<style scoped>
.cost-label { display: none; }
@media (max-width: 767px) {
  .supplier-cost-table,
  .supplier-cost-table tbody { display: block; min-width: 0; }
  .supplier-cost-table thead { display: none; }
  .supplier-cost-table tr {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px 16px;
    padding-block: 16px;
  }
  .supplier-cost-table tr td {
    min-width: 0;
    max-width: none;
    padding: 0;
    text-align: left;
    overflow-wrap: anywhere;
  }
  .supplier-cost-table td:first-child,
  .supplier-cost-table td:last-child { grid-column: 1 / -1; }
  .cost-label {
    display: block;
    margin-bottom: 4px;
    font-size: 12px;
    color: var(--av-color-text-muted);
  }
}
</style>
