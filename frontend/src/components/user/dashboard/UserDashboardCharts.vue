<template>
  <div class="dashboard-charts space-y-5">
    <!-- Date Range Filter -->
    <div class="dashboard-filters" role="group" :aria-label="t('dashboard.timeRange')">
      <div class="dashboard-filter-controls">
        <div class="dashboard-date-control">
          <span class="sr-only">{{ t('dashboard.timeRange') }}</span>
          <DateRangePicker
            :start-date="startDate"
            :end-date="endDate"
            @update:startDate="$emit('update:startDate', $event)"
            @update:endDate="$emit('update:endDate', $event)"
            @change="$emit('dateRangeChange', $event)"
          />
        </div>
        <div class="dashboard-granularity" role="group" :aria-label="t('dashboard.granularity')">
          <span class="sr-only">{{ t('dashboard.granularity') }}</span>
          <button v-for="value in ['day', 'hour']" :key="value" type="button" class="btn btn-ghost"
            :aria-pressed="granularity === value"
            @click="changeGranularity(value)">{{ t(`dashboard.${value}`) }}</button>
        </div>
        <button
          type="button"
          class="dashboard-refresh btn btn-ghost btn-icon"
          :aria-label="t('common.refresh')"
          :title="t('common.refresh')"
          :disabled="loading"
          @click="$emit('refresh')"
        >
          <Icon name="refresh" size="sm" :class="{ 'animate-spin motion-reduce:animate-none': loading }" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- Charts Grid -->
    <div class="dashboard-chart-grid">
      <TokenUsageTrend class="dashboard-trend" :trend-data="trend" :loading="loading" refined />
      <!-- Model Distribution Chart -->
      <section
        class="dashboard-models card relative overflow-hidden p-4 sm:p-5"
        :aria-busy="loading"
        :aria-label="t('dashboard.modelDistribution')"
      >
        <div
          v-if="loading"
          class="absolute inset-0 z-10 flex items-center justify-center bg-white/80 backdrop-blur-sm dark:bg-surface/80"
        >
          <LoadingSpinner size="md" />
        </div>
        <div class="mb-4 flex items-center gap-2">
          <h3 class="text-base font-bold text-ink-strong dark:text-white">
            {{ t('dashboard.modelDistribution') }}
          </h3>
        </div>
        <div class="dashboard-model-content">
          <div v-if="models.length" class="model-ranking">
            <div v-for="(model, index) in models" :key="model.model" class="model-ranking-item">
              <div class="flex items-center justify-between gap-3 text-xs">
                <span class="truncate font-medium" :title="model.model">{{ model.model }}</span>
                <span class="shrink-0 tabular-nums text-ink-muted">{{ modelShare(model.total_tokens).toFixed(1) }}%</span>
              </div>
              <div class="model-track"><div :style="{ width: `${modelShare(model.total_tokens)}%`, backgroundColor: modelColor(index) }" /></div>
            </div>
          </div>
          <p v-else class="py-8 text-center text-sm text-ink-muted">{{ t('dashboard.noDataAvailable') }}</p>
          <div class="max-h-48 w-full min-w-0 flex-1 overflow-auto rounded-xl border-0 dark:border-line-strong">
            <table class="min-w-[30rem] w-full text-xs">
              <caption class="sr-only">
                {{ t('dashboard.modelDistribution') }}
              </caption>
              <thead class="sticky top-0 bg-surface-muted dark:bg-canvas">
                <tr class="text-ink dark:text-ink-muted">
                  <th class="px-3 py-2 text-left font-bold">{{ t('dashboard.model') }}</th>
                  <th class="px-3 py-2 text-right font-bold">{{ t('dashboard.requests') }}</th>
                  <th class="px-3 py-2 text-right font-bold">{{ t('dashboard.tokens') }}</th>
                  <th class="px-3 py-2 text-right font-bold">{{ t('dashboard.actual') }}</th>
                  <th class="px-3 py-2 text-right font-bold">{{ t('dashboard.standard') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-line dark:divide-line">
                <tr v-for="(model, index) in models" :key="model.model">
                  <td
                    class="max-w-[9rem] px-3 py-2 font-semibold text-ink-strong dark:text-white"
                    :title="model.model"
                  >
                    <span class="flex min-w-0 items-center gap-2">
                      <span
                        class="h-2.5 w-2.5 flex-shrink-0 rounded-sm border border-ink-strong/20"
                        :style="{ backgroundColor: modelColor(index) }"
                        aria-hidden="true"
                      />
                      <span class="truncate">{{ model.model }}</span>
                    </span>
                  </td>
                  <td class="px-3 py-2 text-right tabular-nums text-ink dark:text-ink-muted">
                    {{ formatNumber(model.requests) }}
                  </td>
                  <td class="px-3 py-2 text-right tabular-nums text-ink dark:text-ink-muted">
                    {{ formatTokens(model.total_tokens) }}
                  </td>
                  <td class="px-3 py-2 text-right font-semibold tabular-nums text-primary-600 dark:text-primary-300">
                    ${{ formatCost(model.actual_cost) }}
                  </td>
                  <td class="px-3 py-2 text-right tabular-nums text-ink-muted dark:text-ink-muted">
                    ${{ formatCost(model.cost) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Icon from '@/components/icons/Icon.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import { useChartTheme } from '@/composables/useChartTheme'
import type { TrendDataPoint, ModelStat } from '@/types'
import { formatCostFixed as formatCost, formatNumberLocaleString as formatNumber, formatTokensK as formatTokens } from '@/utils/format'

const props = defineProps<{ loading: boolean, startDate: string, endDate: string, granularity: string, trend: TrendDataPoint[], models: ModelStat[] }>()
const emit = defineEmits(['update:startDate', 'update:endDate', 'update:granularity', 'dateRangeChange', 'granularityChange', 'refresh'])
function changeGranularity(value: string) {
  if (value === props.granularity) return
  emit('update:granularity', value)
  emit('granularityChange')
}
const { t } = useI18n()

const { seriesColor: modelColor } = useChartTheme()
const modelTotal = computed(() => props.models.reduce((sum, model) => sum + Math.max(0, model.total_tokens), 0))
const modelShare = (tokens: number) => modelTotal.value > 0 ? Math.max(0, tokens) / modelTotal.value * 100 : 0

</script>

<style scoped>
.dashboard-filters { display: flex; justify-content: flex-end; padding: 0; }
.dashboard-filter-controls { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; max-width: 100%; }
.dashboard-date-control { min-width: 0; max-width: 100%; }
.dashboard-date-control :deep(.date-picker-trigger) { width: auto; }
.dashboard-granularity { display: flex; flex-shrink: 0; gap: 2px; border-radius: 8px; background: var(--av-color-bg-surface-muted); }
.dashboard-granularity .btn { flex-shrink: 0; white-space: nowrap; }
.dashboard-filter-controls button:focus-visible { outline: 2px solid var(--av-color-brand-primary); outline-offset: 2px; }
.dashboard-chart-grid { display: grid; grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr); gap: 24px; }
.dashboard-trend, .dashboard-models { min-width: 0; background: var(--av-color-bg-surface); padding: 24px; border: 1px solid var(--av-panel-line); box-shadow: none; border-radius: 16px; }
.dashboard-trend :deep(h3), .dashboard-models h3 { font-size: 14px; font-weight: 600; margin-bottom: 20px; }
.dashboard-trend :deep(.h-64) { height: 260px; }
.dashboard-model-content { display: flex; flex-direction: column; gap: 20px; }
.model-ranking { display: grid; gap: 14px; max-height: 132px; overflow-y: auto; width: 100%; }
.model-track { height: 5px; background: var(--av-color-bg-surface-muted); border-radius: 4px; margin-top: 8px; overflow: hidden; }
.model-track > div { height: 100%; border-radius: inherit; }
.dashboard-model-content table { min-width: 360px; }
.dashboard-model-content > div:last-child { border-radius: 0; }
@media (max-width: 1023px) {
  .dashboard-chart-grid { grid-template-columns: minmax(0, 1fr); }
}
@container (max-width: 1099px) {
  .dashboard-chart-grid { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 639px) {
  .dashboard-trend, .dashboard-models { padding: 16px; }
  .dashboard-model-content table { min-width: 100%; }
  .dashboard-model-content th, .dashboard-model-content td { padding-inline: 5px; font-size: 11px; }
  .dashboard-filters { justify-content: flex-start; }
  .dashboard-filter-controls { gap: 4px; }
}
</style>
