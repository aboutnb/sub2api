<template>
  <div class="space-y-4">
    <div>
      <label :for="amountInputId" class="mb-1.5 block text-xs font-medium text-ink-muted dark:text-ink-muted">
        {{ t('payment.customAmount') }}
      </label>
      <div class="relative">
        <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-base font-medium text-ink-muted">
          {{ currencySymbol }}
        </span>
        <input
          :id="amountInputId"
          type="text"
          inputmode="decimal"
          :value="customText"
          :placeholder="placeholderText"
          class="input h-11 w-full rounded-md pl-9 pr-3 text-base font-semibold tabular-nums"
          @input="handleInput"
        />
      </div>
    </div>

    <div v-if="filteredAmounts.length">
      <p :id="quickAmountsId" class="mb-1.5 block text-xs font-medium text-ink-muted dark:text-ink-muted">
        {{ t('payment.quickAmounts') }}
      </p>
      <div data-testid="quick-amounts" role="group" :aria-labelledby="quickAmountsId" class="grid grid-cols-2 gap-2 sm:grid-cols-3">
        <button
          v-for="amt in filteredAmounts"
          :key="amt"
          type="button"
          :aria-pressed="modelValue === amt"
          :aria-label="amountAriaLabel(amt)"
          class="min-h-16 min-w-0 rounded-lg border px-3 py-2.5 text-left tabular-nums transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
          :class="modelValue === amt
            ? 'border-primary-500 bg-brand-soft text-primary-700 dark:text-primary-300'
            : 'border-line bg-surface text-ink hover:border-primary-300 hover:bg-brand-soft'"
          :data-testid="`quick-amount-${amt}`"
          @click="selectAmount(amt)"
        >
          <span class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
            <span class="text-base font-semibold leading-5">{{ currencySymbol }}{{ amt }}</span>
            <span
              v-if="amountBadges[amt] || quoteFor(amt).percent > 0"
              aria-hidden="true"
              data-testid="quick-amount-badge"
              class="max-w-full rounded bg-emerald-50 px-1.5 py-0.5 text-[11px] font-medium leading-4 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
            >
              {{ amountBadges[amt] || badgeText(amt) }}
            </span>
          </span>
          <span v-if="showSecondLine" class="mt-1 block text-xs font-normal leading-4 text-ink-muted" data-testid="quick-amount-credited">{{ secondLine(amt) }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { formatPaymentAmount } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
  modelValue: number | null
  min?: number
  max?: number
  currencySymbol?: string
  amountBadges?: Record<number, string>
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  amounts: () => [10, 20, 50, 100, 200, 500],
  min: 0,
  max: 0,
  currencySymbol: '$',
  amountBadges: () => ({}),
  bonusTiers: () => [],
  bonusMode: 'bonus',
  multiplier: 1,
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()
const amountInputId = useId()
const quickAmountsId = useId()

const customText = ref('')

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
  })
}

// 价签文案：赠金「+20%」，折扣「20% OFF」
function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min <= 0 && props.max <= 0) return t('payment.enterAmount')
  const minimum = props.min > 0 ? props.min : 0
  return `${minimum}～${props.max > 0 ? props.max : t('payment.amountNoUpperLimit')}`
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function amountAriaLabel(amt: number): string {
  const badge = props.amountBadges[amt] || (quoteFor(amt).percent > 0 ? badgeText(amt) : '')
  return [
    `${props.currencySymbol}${amt}`,
    badge,
    showSecondLine.value ? secondLine(amt) : '',
  ].filter(Boolean).join(', ')
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val)) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  if (v === null) {
    customText.value = ''
  } else if (String(v) !== customText.value) {
    customText.value = String(v)
  }
}, { immediate: true })
</script>
