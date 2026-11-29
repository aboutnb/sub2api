<template>
  <div class="min-w-0 py-2">
    <h3 class="mb-4 text-sm font-semibold text-ink-strong dark:text-white">
      {{ t('payment.admin.dailyRevenue') }}
    </h3>
    <div class="h-64">
      <div v-if="loading" class="flex h-full items-center justify-center">
        <LoadingSpinner size="md" />
      </div>
      <Line v-else-if="chartData" :data="chartData" :options="chartOptions" :aria-label="t('payment.admin.dailyRevenue')" role="img" />
      <div
        v-else
        class="flex h-full items-center justify-center text-sm text-ink-muted dark:text-ink-muted"
      >
        {{ t('payment.admin.noData') }}
      </div>
    </div>
    <details v-if="!loading && chartData" class="mt-4 border-t border-line pt-3">
      <summary class="w-fit cursor-pointer text-sm text-ink-muted focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500">{{ t('payment.admin.dailyDetails') }}</summary>
      <div tabindex="0" role="region" :aria-label="t('payment.admin.dailyDetails')" class="mt-3 max-h-72 overflow-auto focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500">
        <table class="w-full text-left text-sm tabular-nums">
          <caption class="sr-only">{{ t('payment.admin.dailyDetails') }}</caption>
          <thead><tr class="border-b border-line text-xs text-ink-muted"><th scope="col" class="whitespace-nowrap py-2 pr-5">{{ t('payment.admin.revenueDate') }}</th><th v-for="currency in currencies" :key="currency" scope="col" class="whitespace-nowrap px-3 py-2 text-right">{{ currency }}</th><th scope="col" class="whitespace-nowrap py-2 pl-5 text-right">{{ t('payment.admin.orderCount') }}</th></tr></thead>
          <tbody><tr v-for="day in data" :key="day.date" class="border-b border-line"><th scope="row" class="whitespace-nowrap py-2 pr-5 font-normal">{{ day.date }}</th><td v-for="currency in currencies" :key="currency" class="whitespace-nowrap px-3 py-2 text-right">{{ formatAmount(currency, day.amount[currency] ?? 0) }}</td><td class="py-2 pl-5 text-right">{{ day.count }}</td></tr></tbody>
        </table>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { Line } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { useChartTheme } from '@/composables/useChartTheme'
import type { DailyPaymentStats } from '@/types/payment'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler)

const { t, locale } = useI18n()
const { chartTheme } = useChartTheme()

const props = defineProps<{
  data: DailyPaymentStats[]
  loading?: boolean
}>()

const currencies = computed(() => [...new Set(props.data.flatMap(day => Object.keys(day.amount)))].sort())
function formatAmount(currency: string, amount: number) {
  return new Intl.NumberFormat(locale.value, { style: 'currency', currency }).format(amount)
}

const chartData = computed(() => {
  if (!props.data || props.data.length === 0) return null
  return {
    labels: props.data.map(d => d.date),
    datasets: [
      ...currencies.value.map((currency, index) => {
        const paletteIndex = index % chartTheme.value.series.length
        return {
          label: `${currency} ${t('payment.admin.revenue')}`,
          data: props.data.map(day => day.amount[currency] || 0),
          borderColor: chartTheme.value.series[paletteIndex],
          backgroundColor: chartTheme.value.seriesSoft[paletteIndex],
          fill: currencies.value.length === 1,
          borderWidth: 2,
          tension: 0.3,
          pointRadius: 0,
          pointHoverRadius: 5,
        }
      }),
      {
        label: t('payment.admin.orderCount'),
        data: props.data.map(d => d.count),
        borderColor: chartTheme.value.series[7],
        backgroundColor: chartTheme.value.seriesSoft[7],
        fill: false,
        borderDash: [5, 4],
        borderWidth: 2,
        tension: 0.3,
        pointRadius: 0,
        pointHoverRadius: 5,
        yAxisID: 'y1',
      }
    ]
  }
})

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: { mode: 'index' as const, intersect: false },
  scales: {
    x: {
      grid: { display: false },
      ticks: { color: chartTheme.value.text, maxRotation: 0, maxTicksLimit: 7 },
    },
    y: {
      type: 'linear' as const,
      display: true,
      position: 'left' as const,
      beginAtZero: true,
      title: { display: true, text: t('payment.admin.revenue'), color: chartTheme.value.text },
      grid: { color: chartTheme.value.grid },
      ticks: { color: chartTheme.value.text },
    },
    y1: {
      type: 'linear' as const,
      display: true,
      position: 'right' as const,
      beginAtZero: true,
      title: { display: true, text: t('payment.admin.orderCount'), color: chartTheme.value.text },
      grid: { drawOnChartArea: false },
      ticks: { color: chartTheme.value.series[7], precision: 0 },
    }
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: { color: chartTheme.value.text },
    },
    tooltip: {
      backgroundColor: chartTheme.value.tooltipBackground,
      titleColor: chartTheme.value.tooltipTitle,
      bodyColor: chartTheme.value.tooltipBody,
      borderColor: chartTheme.value.tooltipBorder,
      borderWidth: 1,
    },
  }
}))
</script>
