<template>
  <BaseDialog
    :show="show"
    :title="t('payment.admin.orderDetail')"
    width="wide"
    @close="emit('close')"
  >
    <div v-if="order" class="space-y-4">
      <div class="grid grid-cols-1 gap-x-8 gap-y-4 min-[400px]:grid-cols-2 [&>div]:min-w-0 [&>div]:break-words">
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.orderId') }}</p>
          <p class="font-mono text-sm font-medium text-ink-strong dark:text-white">#{{ order.id }}</p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.status') }}</p>
          <span :class="['badge', statusBadgeClass(order.status)]">
            {{ t('payment.status.' + order.status.toLowerCase(), order.status) }}
          </span>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.baseAmount') }}</p>
          <p class="text-sm font-medium text-ink-strong dark:text-white">{{ paymentAmountSymbol }}{{ baseAmount.toFixed(2) }}</p>
        </div>
        <div v-if="order.fee_rate > 0">
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.fee') }} ({{ order.fee_rate }}%)</p>
          <p class="text-sm font-medium text-ink-strong dark:text-white">{{ paymentAmountSymbol }}{{ feeAmount.toFixed(2) }}</p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.payAmount') }}</p>
          <p class="text-sm font-medium text-ink-strong dark:text-white">{{ paymentAmountSymbol }}{{ order.pay_amount.toFixed(2) }}</p>
        </div>
        <div v-if="(order.bonus_amount ?? 0) > 0">
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.bonusAmount') }}</p>
          <p class="text-sm font-medium text-amber-600 dark:text-amber-400">+{{ creditedAmountSymbol }}{{ (order.bonus_amount ?? 0).toFixed(2) }}</p>
        </div>
        <div v-if="order.amount !== order.pay_amount || (order.bonus_amount ?? 0) > 0">
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.creditedAmount') }}</p>
          <p class="text-sm font-medium text-ink-strong dark:text-white">{{ creditedAmountSymbol }}{{ order.amount.toFixed(2) }}</p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.paymentMethod') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">
            {{ t('payment.methods.' + order.payment_type, order.payment_type) }}
          </p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.admin.orderType') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">
            {{ t('payment.admin.' + order.order_type + 'Order', order.order_type) }}
          </p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.userId') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">#{{ order.user_id }}</p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.orders.createdAt') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">{{ formatDateTime(order.created_at) }}</p>
        </div>
        <div>
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.admin.expiresAt') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">{{ formatDateTime(order.expires_at) }}</p>
        </div>
        <div v-if="order.paid_at">
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.admin.paidAt') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">{{ formatDateTime(order.paid_at) }}</p>
        </div>
        <div v-if="order.completed_at">
          <p class="text-xs text-ink-muted dark:text-ink-muted">{{ t('payment.admin.completedAt') }}</p>
          <p class="text-sm text-ink dark:text-ink-muted">{{ formatDateTime(order.completed_at) }}</p>
        </div>
      </div>

      <div
        v-if="order.refund_amount"
        class="border-t border-line pt-4"
      >
        <h4 class="mb-3 text-sm font-semibold text-ink-strong">
          {{ t('payment.admin.refundInfo') }}
        </h4>
        <div class="space-y-2 break-words text-sm">
          <div>
            <span class="text-ink-muted">{{ t('payment.admin.refundAmount') }}:</span>
            <span class="ml-1 font-medium tabular-nums text-ink-strong">{{ creditedAmountSymbol }}{{ order.refund_amount.toFixed(2) }}</span>
          </div>
          <div v-if="order.refund_reason">
            <span class="text-ink-muted">{{ t('payment.admin.refundReason') }}:</span>
            <span class="ml-1 text-ink">{{ order.refund_reason }}</span>
          </div>
        </div>
      </div>

      <div
        v-if="order.status === 'PENDING' || order.status === 'FAILED' || canRefund(order)"
        class="flex flex-wrap items-center justify-end gap-2 border-t border-line pt-4"
      >
        <button
          v-if="order.status === 'PENDING'"
          type="button"
          @click="emit('cancel', order)"
          class="btn btn-ghost text-danger"
        >
          {{ t('payment.orders.cancel') }}
        </button>
        <button
          v-if="order.status === 'FAILED'"
          type="button"
          @click="emit('retry', order)"
          class="btn btn-sm btn-secondary"
        >
          {{ t('payment.admin.retry') }}
        </button>
        <button
          v-if="canRefund(order)"
          type="button"
          @click="emit('refund', order)"
          class="btn btn-ghost text-danger"
        >
          {{ t('payment.admin.refund') }}
        </button>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { PaymentOrder } from '@/types/payment'
import { statusBadgeClass, canRefund as canRefundStatus, formatOrderDateTime } from '@/components/payment/orderUtils'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  order: PaymentOrder | null
}>()

const creditedAmountSymbol = currencySymbol('USD')

const paymentAmountSymbol = computed(() => currencySymbol(props.order?.currency))

/** 充值金额 (base amount before fee) = pay_amount - fee = pay_amount / (1 + fee_rate/100) */
const baseAmount = computed(() => {
  if (!props.order) return 0
  const feeRate = Number(props.order.fee_rate) || 0
  if (feeRate <= 0) return props.order.pay_amount
  return props.order.pay_amount / (1 + feeRate / 100)
})

/** 手续费 = pay_amount - baseAmount */
const feeAmount = computed(() => {
  if (!props.order) return 0
  const feeRate = Number(props.order.fee_rate) || 0
  if (feeRate <= 0) return 0
  return props.order.pay_amount - baseAmount.value
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'cancel', order: PaymentOrder): void
  (e: 'retry', order: PaymentOrder): void
  (e: 'refund', order: PaymentOrder): void
}>()

function canRefund(order: PaymentOrder): boolean {
  return canRefundStatus(order.status)
}

function formatDateTime(dateStr: string): string {
  return formatOrderDateTime(dateStr)
}
</script>
