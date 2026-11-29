<template>
  <div>
    <label v-if="!hideLabel" class="mb-3 block text-sm font-medium text-ink dark:text-ink-muted">
      {{ t('payment.paymentMethod') }}
    </label>
    <div v-if="hasCryptoMethods && hasRegularMethods" class="mb-3 flex flex-wrap gap-1" role="group" :aria-label="t('payment.paymentCategory')">
      <button type="button" class="btn btn-ghost" :aria-pressed="activeCategory === 'regular'" @click="activeCategory = 'regular'">{{ t('payment.regularPayments') }}</button>
      <button type="button" class="btn btn-ghost" :aria-pressed="activeCategory === 'crypto'" @click="activeCategory = 'crypto'">{{ t('payment.usdtPayments') }}</button>
    </div>
    <div
      data-testid="payment-method-grid"
      class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4"
    >
      <button
        v-for="method in sortedMethods"
        :key="method.type"
        type="button"
        :title="methodLabel(method)"
        :aria-pressed="selected === method.type"
        :disabled="!method.available"
        class="btn btn-ghost min-w-0"
        @click="method.available && emit('select', method.type)"
      >
        <span class="flex w-full min-w-0 items-center justify-center gap-2">
          <img :src="methodIcon(method.type)" alt="" class="h-6 w-6 shrink-0 object-contain" />
          <span class="flex min-w-0 flex-col items-start gap-1 leading-snug">
            <span data-testid="payment-method-label" class="block w-full text-left text-sm font-medium [overflow-wrap:anywhere]">
              {{ methodLabel(method) }}
            </span>
            <span
              v-if="method.fee_rate > 0"
              class="text-[10px] tracking-wide text-ink-muted dark:text-ink-muted"
            >
              {{ t('payment.fee') }} {{ method.fee_rate }}%
            </span>
          </span>
        </span>
        <Icon v-if="selected === method.type" name="check" size="sm" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { BEPUSDT_TRADE_TYPES, METHOD_ORDER, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import paymentIcon from '@/assets/icons/payment.svg'

export interface PaymentMethodOption {
  type: string
  display_name?: string
  fee_rate: number
  available: boolean
}

const props = defineProps<{
  methods: PaymentMethodOption[]
  selected: string
  hideLabel?: boolean
}>()

const emit = defineEmits<{
  select: [type: string]
}>()

const { t } = useI18n()
const cryptoTypes = new Set(BEPUSDT_TRADE_TYPES.map(method => method.value))
const isCryptoMethod = (type: string) => type.startsWith('usdt.') && cryptoTypes.has(type)
const hasCryptoMethods = computed(() => props.methods.some(method => isCryptoMethod(method.type)))
const hasRegularMethods = computed(() => props.methods.some(method => !isCryptoMethod(method.type)))
const activeCategory = ref<'regular' | 'crypto'>(
  props.methods.some(method => method.type === props.selected && isCryptoMethod(method.type)) ? 'crypto' : 'regular',
)
watch(() => props.selected, selected => {
  activeCategory.value = isCryptoMethod(selected) ? 'crypto' : 'regular'
})

const METHOD_ICONS: Record<string, string> = {
  alipay: alipayIcon,
  wxpay: wxpayIcon,
  stripe: stripeIcon,
  airwallex: airwallexIcon,
  credit_card: paymentIcon,
}

const sortedMethods = computed(() => {
  const order: readonly string[] = METHOD_ORDER
  return props.methods.filter(method => !hasCryptoMethods.value || !hasRegularMethods.value || (activeCategory.value === 'crypto') === isCryptoMethod(method.type)).sort((a, b) => {
    const ai = order.indexOf(a.type)
    const bi = order.indexOf(b.type)
    return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
  })
})

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return METHOD_ICONS.alipay
  if (isBuiltInWxpayMethod(type)) return METHOD_ICONS.wxpay
  if (type === 'airwallex') return METHOD_ICONS.airwallex
  return METHOD_ICONS[type] || paymentIcon
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}

</script>
