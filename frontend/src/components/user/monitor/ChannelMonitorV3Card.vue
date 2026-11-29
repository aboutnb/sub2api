<template>
  <article class="group relative z-0 flex min-w-0 flex-col overflow-visible rounded-xl bg-surface p-4 text-left hover:z-20 sm:p-5">
    <header class="flex flex-wrap items-start gap-3">
      <span class="grid h-8 w-8 shrink-0 place-items-center text-ink-muted">
        <ProviderIcon :provider="row.platform" :size="20" />
      </span>
      <div class="min-w-0 flex-1 basis-32">
        <div class="break-words text-sm font-semibold text-ink-strong">{{ groupLabel }}</div>
        <div class="mt-1 flex min-w-0 flex-wrap items-center gap-1.5">
          <span class="rounded-md px-1.5 py-0.5 text-xs font-medium" :class="providerBadgeClass(row.platform)">{{ providerLabel(row.platform) }}</span>
          <span class="rounded-md bg-primary-50 px-1.5 py-0.5 text-xs font-medium tabular-nums text-primary-700 dark:bg-surface-muted dark:text-ink-muted">{{ t('channelMonitorV3.userRate') }} {{ formattedUserRate }}</span>
        </div>
      </div>
      <span class="ml-auto shrink-0 rounded-md px-2 py-1 text-xs font-medium" :class="statusClass">{{ statusText }}</span>
    </header>

    <div class="my-5 grid grid-cols-3 gap-3">
      <div class="min-w-0">
        <div class="text-xs leading-relaxed text-ink-muted">{{ t('channelMonitorV3.cacheRate') }}</div>
        <div class="mt-2 break-words text-base font-semibold tabular-nums text-ink-strong">{{ cacheRate }}</div>
      </div>
      <div class="min-w-0">
        <div class="text-xs leading-relaxed text-ink-muted">{{ t('channelMonitorV3.successRate') }}</div>
        <div class="mt-2 break-words text-base font-semibold tabular-nums" :class="availabilityClass">{{ successRate }}</div>
      </div>
      <div class="min-w-0">
        <div class="text-xs leading-relaxed text-ink-muted">{{ t('channelMonitorV3.ttft') }}</div>
        <div class="mt-2 break-words text-base font-semibold tabular-nums text-ink-strong">{{ ttft }}</div>
      </div>
    </div>

    <ChannelMonitorV3Timeline
      class="mt-auto"
      :buckets="row.buckets"
      :countdown-seconds="countdownSeconds"
      :length="timelineLength"
    />
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorStatus } from '@/api/admin/channelMonitor'
import type { MonitorMatrixRow } from '@/api/channelMonitorV2'
import { availabilityTextClass, formatMonitorMs, formatMonitorPercent } from '@/features/channel-monitor-v2/monitorFormat'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import ProviderIcon from './ProviderIcon.vue'
import ChannelMonitorV3Timeline from './ChannelMonitorV3Timeline.vue'

const props = defineProps<{
  row: MonitorMatrixRow
  countdownSeconds: number
  timelineLength: number
  userRateMultiplier?: number | null
}>()
const { t } = useI18n()
const { statusLabel, statusBadgeClass, providerLabel, providerBadgeClass } = useChannelMonitorFormat()

const groupLabel = computed(() => props.row.group_name || t('channelMonitorV3.unknownGroup'))
const formattedUserRate = computed(() => {
  const value = props.userRateMultiplier
  return typeof value === 'number' && Number.isFinite(value) ? `${value.toFixed(2)}x` : '-'
})
const latestBucket = computed(() => [...props.row.buckets]
  .filter(bucket => bucket.bucket_start && bucket.metrics)
  .sort((a, b) => Date.parse(a.bucket_start) - Date.parse(b.bucket_start))
  .at(-1))
const latestMetrics = computed(() => latestBucket.value?.metrics ?? props.row.metrics)
const latestHealth = computed(() => latestBucket.value?.health ?? props.row.health)
// Cards intentionally show the newest completed bucket, not a range aggregate.
const cacheRate = computed(() => formatMonitorPercent(latestMetrics.value.cache_rate))
const availabilityPercent = computed(() => (1 - latestMetrics.value.error_rate) * 100)
const successRate = computed(() => formatMonitorPercent(availabilityPercent.value / 100))
const availabilityClass = computed(() => availabilityTextClass(availabilityPercent.value))
const ttft = computed(() => formatMonitorMs(latestMetrics.value.ttft.p50_ms))
const monitorStatus = computed<MonitorStatus | null>(() => {
  if (latestHealth.value.overall === 'healthy') return 'operational'
  if (latestHealth.value.overall === 'warning') return 'degraded'
  if (latestHealth.value.overall === 'critical') return 'failed'
  return null
})
const statusText = computed(() => monitorStatus.value ? statusLabel(monitorStatus.value) : t('channelMonitorV3.unknown'))
const statusClass = computed(() => monitorStatus.value
  ? statusBadgeClass(monitorStatus.value)
  : 'bg-surface-muted text-ink dark:bg-surface-muted dark:text-ink-muted')
</script>
