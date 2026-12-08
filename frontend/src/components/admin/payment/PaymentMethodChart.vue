<template>
  <div class="card p-4">
    <h3 class="mb-4 text-sm font-semibold text-ink-strong dark:text-white">
      {{ t('payment.admin.paymentDistribution') }}
    </h3>
    <div
      v-if="!methods?.length"
      class="flex h-32 items-center justify-center text-sm text-ink-muted dark:text-ink-muted"
    >
      {{ t('payment.admin.noData') }}
    </div>
    <div v-else class="space-y-3">
      <div v-for="method in methods" :key="method.type" class="space-y-1">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <span class="inline-block h-2 w-2 shrink-0 rounded-full" :style="{ backgroundColor: methodColor(method.type) }" aria-hidden="true"></span>
            <span class="text-sm text-ink dark:text-ink-muted">
              {{ t('payment.methods.' + method.type, method.type) }}
            </span>
          </div>
          <div class="space-y-1 text-right">
            <span v-for="[currency, amount] in sortedAmounts(method.amount)" :key="currency" class="block text-sm font-medium text-ink-strong dark:text-white">
              {{ formatMoney(currency, amount) }}
            </span>
            <span class="ml-2 text-xs text-ink-muted dark:text-ink-muted">
              ({{ method.count }})
            </span>
          </div>
        </div>
        <div v-for="[currency, amount] in sortedAmounts(method.amount)" :key="currency" class="flex items-center gap-2">
          <span class="w-10 text-xs text-ink-muted dark:text-ink-muted">{{ currency }}</span>
          <div class="h-2 flex-1 overflow-hidden rounded-full bg-surface-muted dark:bg-surface-muted">
            <div
              class="h-full rounded-full transition-[width] motion-reduce:transition-none"
              :style="{ width: barWidth(currency, amount) + '%', backgroundColor: methodColor(method.type) }"
            ></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CurrencyAmounts, PaymentMethodStats } from '@/types/payment'
import { useChartTheme } from '@/composables/useChartTheme'

const { t } = useI18n()

const props = defineProps<{
  methods: PaymentMethodStats[]
}>()

const { chartTheme, seriesColor } = useChartTheme()
const methodPaletteIndex: Record<string, number> = { alipay: 6, wxpay: 7, alipay_direct: 10, wxpay_direct: 1, stripe: 0 }
const methodColor = (method: string) => method in methodPaletteIndex
  ? seriesColor(methodPaletteIndex[method])
  : chartTheme.value.mutedText

const maxAmounts = computed<CurrencyAmounts>(() => {
  return props.methods.reduce<CurrencyAmounts>((maximums, method) => {
    for (const [currency, amount] of Object.entries(method.amount)) {
      maximums[currency] = Math.max(maximums[currency] || 0, amount)
    }
    return maximums
  }, {})
})

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function barWidth(currency: string, amount: number): number {
  return Math.min((amount / (maxAmounts.value[currency] || 1)) * 100, 100)
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>
