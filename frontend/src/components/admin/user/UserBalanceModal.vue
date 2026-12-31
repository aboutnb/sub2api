<template>
  <BaseDialog :show="show" :pending="submitting" :title="operation === 'add' ? t('admin.users.deposit') : t('admin.users.withdraw')" width="narrow" @close="$emit('close')">
    <form v-if="user" id="balance-form" @submit.prevent="handleBalanceSubmit" class="query-controls space-y-5">
      <div class="flex items-center gap-3 border-b border-line pb-4">
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary-100"><span class="text-lg font-medium text-primary-700">{{ user.email.charAt(0).toUpperCase() }}</span></div>
        <div class="min-w-0 flex-1"><p class="break-all font-medium text-ink-strong dark:text-gray-100">{{ user.email }}</p><p class="text-sm tabular-nums text-ink-muted">{{ t('admin.users.currentBalance') }}: ${{ formatBalance(user.balance) }}</p></div>
      </div>
      <div class="grid gap-3" :class="{ 'sm:grid-cols-2': operation === 'add' }">
        <div>
          <label for="admin-balance-amount" class="input-label">{{ operation === 'add' ? t('admin.users.depositAmount') : t('admin.users.withdrawAmount') }}</label>
          <div class="relative flex gap-2">
            <div class="relative min-w-0 flex-1"><div class="absolute left-3 top-1/2 -translate-y-1/2 font-medium text-ink-muted">$</div><input id="admin-balance-amount" v-model.number="form.amount" type="number" step="any" min="0" required class="input pl-8" /></div>
            <button v-if="operation === 'subtract'" type="button" @click="fillAllBalance" class="btn btn-ghost shrink-0 whitespace-nowrap">{{ t('admin.users.withdrawAll') }}</button>
          </div>
        </div>
        <template v-if="operation === 'add'">
          <div>
            <label for="admin-balance-bonus" class="input-label">{{ t('admin.users.depositBonusPercent') }}</label>
            <div class="relative">
              <input
                id="admin-balance-bonus"
                v-model.number="form.bonusPercent"
                type="number"
                inputmode="decimal"
                placeholder="0"
                min="0"
                :max="MAX_RECHARGE_BONUS_PERCENT"
                step="0.01"
                class="input pr-9"
                aria-describedby="admin-balance-bonus-hint"
                :aria-invalid="!validBonus"
              />
              <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-ink-muted" aria-hidden="true">%</span>
            </div>
          </div>
          <p id="admin-balance-bonus-hint" class="col-span-full text-xs" :class="validBonus ? 'text-ink-muted' : 'text-red-600 dark:text-red-400'">
            {{ validBonus ? t('admin.users.depositBonusHint') : bonusError }}
          </p>
        </template>
      </div>
      <div><label for="admin-balance-notes" class="input-label">{{ t('admin.users.notes') }}</label><textarea id="admin-balance-notes" v-model="form.notes" rows="3" class="input"></textarea></div>
      <div v-if="validAmount && validBonus" aria-live="polite" class="space-y-2 border-t border-line pt-4 text-sm tabular-nums">
        <dl v-if="bonusPercent > 0" class="space-y-1 text-ink-muted">
          <div class="flex justify-between gap-2"><dt>{{ t('admin.users.depositPrincipal') }}</dt><dd>${{ formatBalance(form.amount) }}</dd></div>
          <div class="flex justify-between gap-2"><dt>{{ t('admin.users.depositBonusAmount') }}</dt><dd class="text-primary-600 dark:text-primary-400">+${{ formatBalance(bonusAmount) }}</dd></div>
          <div class="flex justify-between gap-2 text-ink-strong"><dt>{{ t('admin.users.depositCredit') }}</dt><dd>${{ formatBalance(creditedAmount) }}</dd></div>
        </dl>
        <div class="flex flex-wrap items-baseline justify-between gap-2"><span class="text-ink-muted">{{ t('admin.users.newBalance') }}:</span><span class="break-all text-lg font-semibold text-ink-strong">${{ formatBalance(calculateNewBalance()) }}</span></div>
      </div>
    </form>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-3">
        <button type="button" :disabled="submitting" @click="$emit('close')" class="btn btn-ghost">{{ t('common.cancel') }}</button>
        <button type="submit" form="balance-form" :disabled="submitting || !validAmount || !validBonus" class="btn" :class="operation === 'add' ? 'btn-primary' : 'btn-danger'">{{ submitting ? t('common.saving') : t('common.confirm') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import { calculateRechargeBonus, isRechargeBonusPercentValid, MAX_RECHARGE_BONUS_PERCENT } from '@/utils/rechargeBonus'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'

const props = defineProps<{ show: boolean, user: AdminUser | null, operation: 'add' | 'subtract' }>()
const emit = defineEmits(['close', 'success']); const { t } = useI18n(); const appStore = useAppStore()

const submitting = ref(false)
const form = reactive({ amount: 0, notes: '', bonusPercent: '' as number | '' })
let pending: { payload: string; key: string } | undefined
watch([() => props.show, () => props.user?.id, () => props.operation], () => {
  pending = undefined
  form.amount = 0
  form.notes = ''
  form.bonusPercent = ''
})
const validAmount = computed(() => Number.isFinite(form.amount) && form.amount > 0)
const bonusPercent = computed(() => props.operation === 'add' && form.bonusPercent !== '' ? form.bonusPercent : 0)
const validBonus = computed(() => isRechargeBonusPercentValid(bonusPercent.value))
const bonusError = computed(() => t('admin.users.depositBonusInvalid', { max: MAX_RECHARGE_BONUS_PERCENT }))
const bonusAmount = computed(() => calculateRechargeBonus(form.amount, bonusPercent.value))
const creditedAmount = computed(() => form.amount + bonusAmount.value)

// 格式化余额：显示完整精度，去除尾部多余的0
const formatBalance = (value: number) => {
  if (value === 0) return '0.00'
  // 最多保留8位小数，去除尾部的0
  const formatted = value.toFixed(8).replace(/\.?0+$/, '')
  // 确保至少有2位小数
  const parts = formatted.split('.')
  if (parts.length === 1) return formatted + '.00'
  if (parts[1].length === 1) return formatted + '0'
  return formatted
}

// 填入全部余额
const fillAllBalance = () => {
  if (props.user) {
    form.amount = props.user.balance
  }
}

const calculateNewBalance = () => {
  if (!props.user) return 0
  const result = props.operation === 'add' ? props.user.balance + creditedAmount.value : props.user.balance - form.amount
  // 避免浮点数精度问题导致的 -0.00 显示
  return Math.abs(result) < 1e-10 ? 0 : result
}
const handleBalanceSubmit = async () => {
  if (!props.user || submitting.value) return
  if (!validAmount.value) {
    appStore.showError(t('admin.users.amountRequired'))
    return
  }
  if (!validBonus.value) {
    appStore.showError(bonusError.value)
    return
  }
  // 退款时验证金额不超过实际余额
  if (props.operation === 'subtract' && form.amount > props.user.balance) {
    appStore.showError(t('admin.users.insufficientBalance'))
    return
  }
  submitting.value = true
  try {
    // Retry an ambiguous response with the same key, never reusing it for a different adjustment.
    const payload = JSON.stringify([props.user.id, form.amount, props.operation, form.notes, bonusPercent.value])
    if (pending?.payload !== payload) {
      const key = globalThis.crypto?.randomUUID?.() ?? `balance-${Date.now()}-${Math.random().toString(36).slice(2)}`
      pending = { payload, key }
    }
    await adminAPI.users.updateBalance(props.user.id, form.amount, props.operation, form.notes, bonusPercent.value || undefined, pending.key)
    pending = undefined
    appStore.showSuccess(t('common.success')); emit('success'); emit('close')
  } catch (e) {
    appStore.showError(extractApiErrorMessage(e, t('common.error')))
  } finally { submitting.value = false }
}
</script>
