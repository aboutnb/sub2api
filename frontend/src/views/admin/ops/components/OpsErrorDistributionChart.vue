<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, ArcElement, Legend, Tooltip } from 'chart.js'
import { Doughnut } from 'vue-chartjs'
import type { OpsErrorDistributionResponse } from '@/api/admin/ops'
import type { ChartState } from '../types'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { useChartTheme } from '@/composables/useChartTheme'

ChartJS.register(ArcElement, Tooltip, Legend)

interface Props {
  data: OpsErrorDistributionResponse | null
  loading: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'openDetails'): void
}>()
const { t } = useI18n()
const { chartTheme } = useChartTheme()

const colors = computed(() => ({
  blue: chartTheme.value.series[0],
  red: chartTheme.value.series[8],
  orange: chartTheme.value.series[2],
  gray: chartTheme.value.mutedText,
  text: chartTheme.value.mutedText
}))

const totalSlaErrors = computed(() =>
  (props.data?.items ?? []).reduce((total, item) => total + Number(item.sla || 0), 0)
)

const hasData = computed(() => totalSlaErrors.value > 0)

const state = computed<ChartState>(() => {
  if (hasData.value) return 'ready'
  if (props.loading) return 'loading'
  return 'empty'
})

interface ErrorCategory {
  label: string
  count: number
  color: string
}

const categories = computed<ErrorCategory[]>(() => {
  if (!props.data) return []

  let upstream = 0 // 502, 503, 504
  let client = 0 // 4xx
  let system = 0 // 500
  let other = 0

  for (const item of props.data.items || []) {
    const code = Number(item.status_code || 0)
    const count = Number(item.sla || 0)
    if (!Number.isFinite(code) || !Number.isFinite(count)) continue

    if ([502, 503, 504].includes(code)) upstream += count
    else if (code >= 400 && code < 500) client += count
    else if (code === 500) system += count
    else other += count
  }

  const out: ErrorCategory[] = []
  if (upstream > 0) out.push({ label: t('admin.ops.upstream'), count: upstream, color: colors.value.orange })
  if (client > 0) out.push({ label: t('admin.ops.client'), count: client, color: colors.value.blue })
  if (system > 0) out.push({ label: t('admin.ops.system'), count: system, color: colors.value.red })
  if (other > 0) out.push({ label: t('admin.ops.other'), count: other, color: colors.value.gray })
  return out
})

const topReason = computed(() => {
  if (categories.value.length === 0) return null
  return categories.value.reduce((prev, cur) => (cur.count > prev.count ? cur : prev))
})

const chartData = computed(() => {
  if (!hasData.value || categories.value.length === 0) return null
  return {
    labels: categories.value.map((c) => c.label),
    datasets: [
      {
        data: categories.value.map((c) => c.count),
        backgroundColor: categories.value.map((c) => c.color),
        borderWidth: 0
      }
    ]
  }
})

const options = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: { display: false },
    tooltip: {
      backgroundColor: chartTheme.value.tooltipBackground,
      titleColor: chartTheme.value.tooltipTitle,
      bodyColor: chartTheme.value.tooltipBody,
      borderColor: chartTheme.value.tooltipBorder,
      borderWidth: 1
    }
  }
}))
</script>

<template>
  <div class="flex h-full flex-col rounded-xl bg-surface p-4 sm:p-5">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
      <h3 class="flex items-center gap-2 text-sm font-semibold text-ink-strong dark:text-white">
        <svg class="h-4 w-4 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
          />
        </svg>
        {{ t('admin.ops.errorDistribution') }}
        <HelpTooltip :content="t('admin.ops.tooltips.errorDistribution')" />
      </h3>
      <button
        type="button"
        class="btn btn-ghost btn-sm shrink-0"
        :disabled="state !== 'ready'"
        :title="t('admin.ops.errorTrend')"
        @click="emit('openDetails')"
      >
        {{ t('admin.ops.requestDetails.details') }}
      </button>
    </div>

    <div class="relative min-h-60 flex-1">
      <div v-if="state === 'ready' && chartData" class="flex h-full min-h-60 flex-wrap items-center justify-center gap-x-6 gap-y-4 py-2">
        <div class="relative h-40 w-40 shrink-0">
          <Doughnut :data="chartData" :options="{ ...options, cutout: '65%' }" />
          <span aria-hidden="true" class="pointer-events-none absolute inset-0 flex items-center justify-center text-2xl font-semibold tabular-nums text-ink-strong">{{ totalSlaErrors.toLocaleString() }}</span>
        </div>
        <div class="min-w-0 flex-1 basis-36">
          <div v-if="topReason" class="mb-3 text-xs font-medium text-ink-strong dark:text-white">
            {{ t('admin.ops.top') }}: <span :style="{ color: topReason.color }">{{ topReason.label }}</span>
          </div>
          <dl class="space-y-2.5 text-xs">
            <div v-for="item in categories" :key="item.label" class="flex items-center justify-between gap-3">
              <dt class="flex min-w-0 items-center gap-2 text-ink-muted">
                <span aria-hidden="true" class="h-2 w-2 shrink-0 rounded-full" :style="{ backgroundColor: item.color }"></span>
                <span class="break-words">{{ item.label }}</span>
              </dt>
              <dd class="shrink-0 font-medium tabular-nums text-ink-strong">{{ item.count.toLocaleString() }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <div v-else class="flex h-full min-h-60 items-center justify-center">
        <div v-if="state === 'loading'" class="animate-pulse text-sm text-ink-muted">{{ t('common.loading') }}</div>
        <EmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyError')" />
      </div>
    </div>
  </div>
</template>
