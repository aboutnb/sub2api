<script setup lang="ts">
import { QUOTA_THRESHOLD_TYPE_FIXED, QUOTA_THRESHOLD_TYPE_PERCENTAGE, type QuotaThresholdType } from '@/constants/account'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'

const unitOptions = [
  { value: QUOTA_THRESHOLD_TYPE_FIXED, label: '$' },
  { value: QUOTA_THRESHOLD_TYPE_PERCENTAGE, label: '%' },
]

defineProps<{
  label: string
  enabled: boolean | null
  threshold: number | null
  thresholdType: QuotaThresholdType | null
}>()

const emit = defineEmits<{
  'update:enabled': [value: boolean | null]
  'update:threshold': [value: number | null]
  'update:thresholdType': [value: QuotaThresholdType | null]
}>()
</script>

<template>
  <div class="flex items-center gap-1.5">
    <Toggle :model-value="!!enabled" :aria-label="label" @update:model-value="emit('update:enabled', $event)" />
    <template v-if="enabled">
      <input
        :value="threshold"
        @input="emit('update:threshold', parseFloat(($event.target as HTMLInputElement).value) || null)"
        type="number"
        min="0"
        :max="thresholdType === QUOTA_THRESHOLD_TYPE_PERCENTAGE ? 100 : undefined"
        :step="thresholdType === QUOTA_THRESHOLD_TYPE_PERCENTAGE ? 1 : 0.01"
        class="input py-1 text-sm flex-1 min-w-0"
      />
      <Select
        :model-value="thresholdType || QUOTA_THRESHOLD_TYPE_FIXED"
        :options="unitOptions"
        :aria-label="`${label} ($ / %)`"
        @update:model-value="emit('update:thresholdType', $event as QuotaThresholdType)"
        class="w-[4.5rem] shrink-0"
      />
    </template>
  </div>
</template>
