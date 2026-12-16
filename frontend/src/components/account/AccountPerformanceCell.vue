<template>
  <div class="min-w-[150px] text-xs" :class="{ 'performance-compact': compact }" :title="t('accountPerformance.semantics', { minutes: windowMinutes })">
    <div v-for="line in lines" :key="line.key" :data-metric="line.key" class="flex justify-between gap-3 py-0.5">
      <span class="inline-flex items-center text-gray-500 dark:text-gray-400">
        {{ line.label }}
        <HelpTooltip v-if="line.key === 'tps' || line.key === 'ttft' || line.key === 'degradation'" :aria-label="line.label" :content="line.tooltip" trigger="click" width-class="w-80" />
        <HelpTooltip v-if="line.key === 'generation-tps'" :aria-label="line.label" :content="line.tooltip" trigger="click" width-class="w-80" />
        <template v-if="line.key === 'cache'">
          <NewFeatureBadge v-if="noticeUserId != null" :notice-id="NEW_FEATURE_NOTICES.accountAverageCache" :user-id="noticeUserId" compact />
          <HelpTooltip data-testid="cache-help" :aria-label="t('accountPerformance.avgCache')" :content="cacheTooltip" trigger="click" width-class="w-80" />
        </template>
        <template v-if="line.key === 'upstream'">
          <NewFeatureBadge v-if="noticeUserId != null" :notice-id="NEW_FEATURE_NOTICES.accountUpstreamHTTPErrorRate" :user-id="noticeUserId" compact />
          <HelpTooltip data-testid="upstream-error-help" :aria-label="t('accountPerformance.upstreamErrorRate')" :content="upstreamTooltip" trigger="click" width-class="w-80" />
        </template>
      </span>
      <span class="font-mono tabular-nums" :class="unavailable || loading ? uncollectedClass : line.color">{{ loading ? t('accountPerformance.loading') : unavailable ? t('accountPerformance.unavailable') : line.value }}</span>
    </div>
    <button v-if="canConfigure" type="button" data-testid="performance-configure" class="btn btn-ghost mt-1" @click="emit('configure')">
      <span v-if="metrics?.config?.enabled" class="mr-1 inline-block h-1.5 w-1.5 rounded-full" :class="metrics.paused ? 'bg-amber-500' : 'bg-emerald-500'" :title="t('accountPerformance.monitorActive')" />
      {{ metrics?.paused ? t('accountPerformance.paused') : t('accountPerformance.configure') }}
    </button>
    <span v-else-if="metrics?.paused" class="text-amber-600">{{ t('accountPerformance.paused') }}</span>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { performanceWindowMinutes, type AccountPerformance } from '@/types/accountPerformance'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { firstTokenSeverity, tpsSeverity, cacheRateSeverity, LATENCY_TEXT_CLASSES, type LatencySeverity } from '@/utils/latencyHealth'
import { upstreamErrorRateColorClass } from '@/utils/opsMetricThresholds'
const props = withDefaults(defineProps<{ metrics?: Partial<AccountPerformance>; loading?: boolean; unavailable?: boolean; canConfigure?: boolean; noticeUserId?: number | null; upstreamErrorThreshold?: number | null; compact?: boolean }>(), {canConfigure:true})
const emit = defineEmits<{configure: []}>()
const {t}=useI18n()
const windowMinutes = computed(() => performanceWindowMinutes(props.metrics))
const uncollectedClass = 'text-gray-500 dark:text-gray-400'
const metricColor = (value: number | null | undefined, classify: (value: number) => LatencySeverity) =>
 value == null || !Number.isFinite(value) || value < 0 ? uncollectedClass : LATENCY_TEXT_CLASSES[classify(value)]
// A collected probe result is either healthy (0%) or contains degradation (>0%),
// matching the quality monitor's healthy/degraded colors.
const degradationColor = (value: number | null | undefined) =>
 value != null && value > 100 ? uncollectedClass : metricColor(value, n => n > 0 ? 'critical' : 'good')
const format=(n: number | null | undefined,unit:string,divisor=1) => n == null || !Number.isFinite(n) || n < 0 ? t('accountPerformance.uncollected') : (n/divisor).toFixed(divisor===1000?2:1)+unit
const sampled = (value: number | null | undefined, samples: number | undefined, percent = false) =>
 value != null && Number.isFinite(value) && value >= 0 && (!percent || value <= 100) && Number.isSafeInteger(samples) && (samples ?? 0) > 0 ? value : null
const minimumSamples = computed(() => Math.max(1, props.metrics?.config?.min_samples ?? 1))
const sampleTooltip = (samples: number | undefined, quality = false) =>
 t('accountPerformance.metricSamples', { samples: samples ?? 0, minimum: minimumSamples.value }) + ' ' + t(quality ? 'accountPerformance.qualityNote' : 'accountPerformance.semantics', { minutes: windowMinutes.value })
const upstream = computed(() => props.metrics?.upstream_error)
const upstreamPercent = computed(() => {
 const e = upstream.value
 if (!e || e.source !== 'process_local_http_responses' || !Number.isSafeInteger(e.total) || e.total <= 0 || !Number.isSafeInteger(e.failures) || e.failures < 0 || e.failures > e.total || e.percent == null || !Number.isFinite(e.percent) || e.percent < 0 || e.percent > 100) return null
 return 100 * e.failures / e.total
})
const upstreamValue = computed(() => upstreamPercent.value == null
 ? t('accountPerformance.uncollected')
 : format(upstreamPercent.value, '%') + ' · ' + t('accountPerformance.localSample'))
const upstreamColor = computed(() => {
 if (upstreamPercent.value == null) return uncollectedClass
 const config = props.metrics?.config
 if (config?.enabled && (config.upstream_error.min != null || config.upstream_error.max != null)) {
  if ((upstream.value?.total ?? 0) < minimumSamples.value) return uncollectedClass
  const { min, max } = config.upstream_error
  return LATENCY_TEXT_CLASSES[(min != null && upstreamPercent.value < min) || (max != null && upstreamPercent.value > max) ? 'critical' : 'good']
 }
 return upstreamErrorRateColorClass(upstreamPercent.value, props.upstreamErrorThreshold ?? 5)
})
const upstreamTooltip = computed(() => {
 const e = upstream.value
 return t('accountPerformance.upstreamHTTPNote', { minutes: windowMinutes.value, failures: e?.failures ?? 0, total: e?.total ?? 0, since: e?.observed_since ?? '—', validity: t(e?.window_complete ? 'accountPerformance.localWindowComplete' : 'accountPerformance.partialHistory') })
})
const cachePercent = computed(() => {
 const value = props.metrics?.avg_cache_percent
 const samples = props.metrics?.cache_samples
 return value != null && Number.isFinite(value) && value >= 0 && value <= 100 && Number.isSafeInteger(samples) && (samples ?? 0) > 0 ? value : null
})
const cacheTooltip = computed(() => t('accountPerformance.cacheNote', { minutes: windowMinutes.value, samples: props.metrics?.cache_samples ?? 0 }))
const lines=computed(()=>[
 {key:'tps',label:t('accountPerformance.tps'),value:format(sampled(props.metrics?.avg_tps,props.metrics?.tps_samples),' t/s'),color:metricColor(sampled(props.metrics?.avg_tps,props.metrics?.tps_samples),tpsSeverity),tooltip:sampleTooltip(props.metrics?.tps_samples)},
 {key:'generation-tps',label:t('accountPerformance.generationTps'),value:format(sampled(props.metrics?.avg_generation_tps,props.metrics?.generation_tps_samples),' t/s'),color:metricColor(sampled(props.metrics?.avg_generation_tps,props.metrics?.generation_tps_samples),tpsSeverity),tooltip:t('accountPerformance.generationTpsNote',{samples:props.metrics?.generation_tps_samples??0,minutes:windowMinutes.value})},
 {key:'degradation',label:t('accountPerformance.degradation', { minutes: windowMinutes.value }),value:format(sampled(props.metrics?.degradation_percent,props.metrics?.quality_samples,true),'%'),color:degradationColor(sampled(props.metrics?.degradation_percent,props.metrics?.quality_samples,true)),tooltip:sampleTooltip(props.metrics?.quality_samples,true)},
 {key:'ttft',label:t('accountPerformance.ttft'),value:format(sampled(props.metrics?.avg_ttft_ms,props.metrics?.ttft_samples),'s',1000),color:metricColor(sampled(props.metrics?.avg_ttft_ms,props.metrics?.ttft_samples),firstTokenSeverity),tooltip:sampleTooltip(props.metrics?.ttft_samples)},
 {key:'cache',label:t('accountPerformance.avgCache'),value:format(cachePercent.value,'%'),color:metricColor(cachePercent.value,cacheRateSeverity)},
 {key:'upstream',label:t('accountPerformance.upstreamErrorRate'),value:upstreamValue.value,color:upstreamColor.value}
])
</script>

<style scoped>
.performance-compact {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: 1rem;
  row-gap: 0.125rem;
  min-width: 22rem;
}
.performance-compact > [data-metric] {
  align-items: center;
  gap: 0.5rem;
  padding-block: 0;
  min-height: 1.5rem;
}
.performance-compact > .btn {
  justify-self: end;
  margin-top: 0;
  min-height: 1.5rem;
  padding: 0.125rem 0.5rem;
  font-size: 0.75rem;
  line-height: 1.25rem;
}
</style>
