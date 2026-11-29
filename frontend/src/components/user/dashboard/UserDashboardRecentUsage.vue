<template>
  <section class="card overflow-hidden" :aria-label="t('dashboard.recentUsage')">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line px-4 py-4 dark:border-line sm:px-5">
      <div class="flex items-center gap-2">
        <h2 class="text-base font-bold text-ink-strong dark:text-white sm:text-lg">
          {{ t('dashboard.recentUsage') }}
        </h2>
      </div>
      <span class="text-xs font-medium text-ink-muted">
        {{ t('dashboard.last7Days') }}
      </span>
    </div>
    <div class="p-4 sm:p-5">
      <div v-if="loading" class="flex items-center justify-center py-12" aria-live="polite">
        <LoadingSpinner size="lg" />
      </div>
      <div v-else-if="data.length === 0" class="py-8">
        <EmptyState :title="t('dashboard.noUsageRecords')" :description="t('dashboard.startUsingApi')" />
      </div>
      <div v-else class="divide-y divide-line">
        <article
          v-for="log in data"
          :key="log.id"
          class="flex flex-col gap-3 py-3 transition-colors duration-150 first:pt-0 last:pb-3 hover:bg-primary-50/40 sm:flex-row sm:items-center sm:justify-between sm:px-2 dark:hover:bg-primary-900/10"
        >
          <div class="flex min-w-0 items-center gap-3">
            <div class="flex h-9 w-9 flex-shrink-0 items-center justify-center text-primary-700 dark:text-primary-300">
              <Icon name="beaker" size="md" class="text-primary-600 dark:text-primary-400" />
            </div>
            <div class="min-w-0">
              <p class="truncate text-sm font-bold text-ink-strong dark:text-white" :title="log.model">
                {{ log.model }}
              </p>
              <p class="mt-0.5 text-xs leading-5 text-ink dark:text-ink-muted">
                {{ formatDateTime(log.created_at) }}
              </p>
            </div>
          </div>
          <div class="pl-0 text-left dark:border-accent-700 sm:border-l-0 sm:pl-0 sm:text-right">
            <p class="text-sm font-bold tabular-nums">
              <span class="text-primary-700 dark:text-primary-300" :title="t('dashboard.actual')">
                ${{ formatCost(log.actual_cost) }}
              </span>
              <span class="font-medium text-ink-muted dark:text-ink-muted" :title="t('dashboard.standard')">
                / ${{ formatCost(log.total_cost) }}
              </span>
            </p>
            <p class="mt-0.5 text-xs tabular-nums text-ink dark:text-ink-muted">
              {{ (log.input_tokens + log.output_tokens).toLocaleString() }} tokens
            </p>
          </div>
        </article>

        <router-link
          to="/usage"
          class="flex min-h-11 items-center justify-center gap-2 py-3 text-sm font-semibold text-primary-700 transition-colors hover:text-primary-900 dark:text-primary-300 dark:hover:text-primary-200"
        >
          {{ t('dashboard.viewAllUsage') }}
          <Icon name="arrowRight" size="sm" aria-hidden="true" />
        </router-link>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{
  data: UsageLog[]
  loading: boolean
}>()
const { t } = useI18n()
const formatCost = (c: number) => c.toFixed(4)
</script>
