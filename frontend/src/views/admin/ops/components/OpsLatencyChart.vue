<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, BarElement, CategoryScale, Legend, LinearScale, Tooltip } from 'chart.js'
import { Bar } from 'vue-chartjs'
import type { OpsLatencyHistogramResponse } from '@/api/admin/ops'
import type { ChartState } from '../types'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { useChartTheme } from '@/composables/useChartTheme'

ChartJS.register(BarElement, CategoryScale, LinearScale, Tooltip, Legend)

interface Props {
  latencyData: OpsLatencyHistogramResponse | null
  loading: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()
const { chartTheme } = useChartTheme()

const colors = computed(() => ({
  blue: chartTheme.value.series[0],
  grid: chartTheme.value.grid,
  text: chartTheme.value.mutedText
}))

const hasData = computed(() => (props.latencyData?.total_requests ?? 0) > 0)

const state = computed<ChartState>(() => {
  if (hasData.value) return 'ready'
  if (props.loading) return 'loading'
  return 'empty'
})

const chartData = computed(() => {
  if (!props.latencyData || !hasData.value) return null
  const c = colors.value
  return {
    labels: props.latencyData.buckets.map((b) => b.range),
    datasets: [
      {
        label: t('admin.ops.requests'),
        data: props.latencyData.buckets.map((b) => b.count),
        backgroundColor: c.blue,
        borderRadius: 4,
        barPercentage: 0.6
      }
    ]
  }
})

const options = computed(() => {
  const c = colors.value
  return {
    responsive: true,
    maintainAspectRatio: false,
    animation: false as const,
    plugins: {
      legend: { display: false },
      tooltip: {
        backgroundColor: chartTheme.value.tooltipBackground,
        titleColor: chartTheme.value.tooltipTitle,
        bodyColor: chartTheme.value.tooltipBody,
        borderColor: chartTheme.value.tooltipBorder,
        borderWidth: 1
      }
    },
    scales: {
      x: {
        grid: { display: false },
        ticks: { color: c.text, font: { size: 12 }, maxRotation: 0, autoSkip: true }
      },
      y: {
        beginAtZero: true,
        grid: { color: c.grid, borderDash: [4, 4] },
        ticks: { color: c.text, font: { size: 12 }, precision: 0 }
      }
    }
  }
})
</script>

<template>
  <div class="flex h-full min-w-0 flex-col rounded-xl bg-surface p-4 sm:p-5" :aria-busy="loading">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
      <h3 class="flex min-w-0 items-center gap-2 text-sm font-semibold text-ink-strong">
        <Icon name="clock" size="sm" class="shrink-0 text-primary-500" aria-hidden="true" />
        <span class="min-w-0 break-words">{{ t('admin.ops.latencyHistogram') }}</span>
        <HelpTooltip :content="t('admin.ops.tooltips.latencyHistogram')" />
      </h3>
      <span v-if="hasData" class="text-xs tabular-nums text-ink-muted">
        {{ t('admin.ops.requests') }} · {{ latencyData?.total_requests.toLocaleString() }}
      </span>
    </div>

    <div class="relative min-h-0 min-w-0 flex-1">
      <template v-if="state === 'ready' && chartData">
        <Bar :data="chartData" :options="options" aria-hidden="true" />
        <table class="sr-only">
          <caption>{{ t('admin.ops.latencyHistogram') }}: {{ t('admin.ops.requests') }}</caption>
          <tbody>
            <tr v-for="bucket in latencyData?.buckets" :key="bucket.range">
              <th scope="row">{{ bucket.range }}</th>
              <td>{{ bucket.count }}</td>
            </tr>
          </tbody>
        </table>
      </template>
      <div v-else class="flex h-full items-center justify-center">
        <div v-if="state === 'loading'" class="animate-pulse text-sm text-ink-muted">{{ t('common.loading') }}</div>
        <EmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyRequest')" />
      </div>
    </div>
  </div>
</template>
