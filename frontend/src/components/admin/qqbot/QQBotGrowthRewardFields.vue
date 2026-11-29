<template>
  <section class="query-controls min-w-0 space-y-3">
    <h3 class="text-sm font-medium">{{ t('qqbot.rewardEditor.items') }}</h3>
    <div class="grid items-start gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <label class="block min-w-0 space-y-1 text-sm">{{ t('qqbot.rewardEditor.type') }}
        <Select :model-value="reward.type" :options="typeOptions" :disabled="disabled" :aria-label="t('qqbot.rewardEditor.type')" :data-testid="fieldId('reward-type')" @update:model-value="changeType" />
      </label>
      <label v-if="reward.type === 'balance'" class="block min-w-0 space-y-1 text-sm">{{ t('qqbot.rewardEditor.amount') }}<input v-model.number="reward.amount" :data-testid="fieldId('reward-amount')" type="number" min="0" max="1000" step="0.00000001" required class="input" /></label>
      <label v-else class="block min-w-0 space-y-1 text-sm">{{ t(reward.type === 'chances' ? 'qqbot.rewardEditor.chancesQuantity' : reward.type === 'coupon' ? 'qqbot.rewardEditor.couponQuantity' : 'qqbot.rewardEditor.quantity') }}<input v-model.number="reward.quantity" :data-testid="fieldId(reward.type === 'chances' ? 'chances' : 'reward-quantity')" type="number" min="0" :max="reward.type === 'coupon' ? 100 : 1000" step="1" required class="input" /></label>
      <div v-if="reward.type === 'coupon'" class="min-w-0 space-y-1 text-sm"><span>{{ t('coupon.template') }}</span><CouponTemplateSelect v-model="reward.coupon_template_id" required /></div>
      <template v-if="reward.type === 'physical' || reward.type === 'other'">
        <label class="block space-y-1">{{ t('qqbot.redemption.prize') }}<input v-model="reward.prize_name" :data-testid="fieldId('prize-name')" maxlength="100" :required="reward.quantity > 0" class="input" /></label>
        <label class="block space-y-1">{{ t('qqbot.redemption.instructions') }}<textarea v-model="reward.claim_instructions" :data-testid="fieldId('instructions')" maxlength="500" rows="2" class="input" /></label>
      </template>
    </div>
    <p v-if="reward.type === 'coupon'" class="text-xs text-gray-500">{{ t('coupon.costHint') }}</p>
    <p class="text-xs text-gray-500">{{ t(reward.type === 'coupon' ? 'coupon.qqHelp' : 'qqbot.growth.rewardHelp') }}</p>
  </section>
</template>
<script setup lang="ts">
import CouponTemplateSelect from './CouponTemplateSelect.vue'
import Select from '@/components/common/Select.vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { QQGrowthReward, QQRewardType } from '@/api/qqbot'
const { t } = useI18n()
const reward = defineModel<QQGrowthReward>({ required: true })
const props = defineProps<{ prefix: string; index?: number; allowedTypes?: QQRewardType[]; disabled?: boolean }>()
const types: QQRewardType[] = ['chances', 'balance', 'physical', 'other', 'coupon']
const typeOptions = computed(() => (props.allowedTypes ?? types).map(value => ({ value, label: t('qqbot.rewardEditor.types.' + value) })))
function fieldId(name: string) { return props.prefix + '-' + name + (props.index === undefined ? '' : '-' + props.index) }
function changeType(value: string | number | boolean | null) {
  if (props.disabled || value === reward.value.type || !(props.allowedTypes ?? types).includes(value as QQRewardType)) return
  const type = value as QQRewardType
  reward.value = { type, amount: 0, quantity: ['physical', 'other', 'coupon'].includes(type) ? 1 : 0, prize_name: '', claim_instructions: '' }
}
</script>
