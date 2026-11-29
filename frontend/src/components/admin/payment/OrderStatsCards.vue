<template>
  <div class="payment-summary grid grid-cols-2 gap-x-6 gap-y-5 border-y border-line py-5 lg:grid-cols-4">
    <!-- Today Revenue -->
    <div class="min-w-0">
      <div class="flex items-start gap-3">
        <div class="payment-summary-icon">
          <Icon name="dollar" size="md" :stroke-width="1.75" />
        </div>
        <div class="payment-summary-content">
          <p class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('payment.admin.todayRevenue') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.today_amount)" :key="currency" class="payment-summary-value">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-ink-muted dark:text-ink-muted">
            {{ stats.today_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Total Revenue -->
    <div class="min-w-0">
      <div class="flex items-start gap-3">
        <div class="payment-summary-icon">
          <Icon name="creditCard" size="md" :stroke-width="1.75" />
        </div>
        <div class="payment-summary-content">
          <p class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('payment.admin.totalRevenue') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.total_amount)" :key="currency" class="payment-summary-value">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-ink-muted dark:text-ink-muted">
            {{ stats.total_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Today Orders -->
    <div class="min-w-0">
      <div class="flex items-start gap-3">
        <div class="payment-summary-icon">
          <Icon name="chart" size="md" :stroke-width="1.75" />
        </div>
        <div class="payment-summary-content">
          <p class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('payment.admin.todayOrders') }}</p>
          <p class="payment-summary-value">{{ stats.today_count }}</p>
        </div>
      </div>
    </div>

    <!-- Average Amount -->
    <div class="min-w-0">
      <div class="flex items-start gap-3">
        <div class="payment-summary-icon">
          <Icon name="chart" size="md" :stroke-width="1.75" />
        </div>
        <div class="payment-summary-content">
          <p class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('payment.admin.avgAmount') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.avg_amount)" :key="currency" class="payment-summary-value">
            {{ formatMoney(currency, amount) }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()

defineProps<{
  stats: DashboardStats
}>()

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>

<style scoped>
.payment-summary-icon { @apply mt-0.5 shrink-0 text-primary-600 dark:text-primary-300; }
.payment-summary-content { min-width: 0; }
.payment-summary p { overflow-wrap: anywhere; }
.payment-summary-value { @apply mt-1 text-xl font-semibold tabular-nums text-ink-strong; }
@media (max-width: 639px) {
  .payment-summary { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .payment-summary-icon { display: none; }
  .payment-summary-content { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); align-items: baseline; width: 100%; gap: 4px 12px; }
  .payment-summary p { grid-column: 2; text-align: right; }
  .payment-summary p:first-child { grid-column: 1; grid-row: 1; text-align: left; }
  .payment-summary-value { margin-top: 0; font-size: 18px; }
}
</style>
