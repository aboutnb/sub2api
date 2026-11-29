<template>
  <div class="flex min-w-0 items-start gap-2 border-t py-3"
       :class="isEmpty ? 'border-red-400 dark:border-red-500' : 'border-line'">
    <!-- Token mode: context range + prices ($/MTok) -->
    <template v-if="mode === 'token'">
      <div class="pricing-interval-grid grid min-w-0 flex-1 gap-2">
        <div>
          <label :for="fieldId('min_tokens')" class="text-xs text-ink-muted">{{ t('admin.channels.form.minTokens') }}</label>
          <input :id="fieldId('min_tokens')" :value="interval.min_tokens" @input="emitField('min_tokens', toInt(($event.target as HTMLInputElement).value))"
            type="number" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div>
          <label :for="fieldId('max_tokens')" class="text-xs text-ink-muted">{{ t('admin.channels.form.maxTokens') }} <span class="text-ink-muted">{{ t('admin.channels.form.inclusive') }}</span></label>
          <input :id="fieldId('max_tokens')" :value="interval.max_tokens ?? ''" @input="emitField('max_tokens', toIntOrNull(($event.target as HTMLInputElement).value))"
            type="number" min="0" class="input mt-0.5 text-xs" :placeholder="'∞'" />
        </div>
        <div>
          <label :for="fieldId('input_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.inputPrice') }} <span v-if="isEmpty" class="text-red-500">*</span> <span class="text-ink-muted">{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('input_price')" :value="interval.input_price" @input="emitField('input_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div>
          <label :for="fieldId('output_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.outputPrice') }} <span v-if="isEmpty" class="text-red-500">*</span> <span class="text-ink-muted">{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('output_price')" :value="interval.output_price" @input="emitField('output_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div>
          <label :for="fieldId('cache_write_price')" class="text-xs text-ink-muted">{{ t(props.platform === 'openai' ? 'admin.channels.form.cacheWrite30mPrice' : 'admin.channels.form.cacheWrite5mPriceShort') }} <span class="text-ink-muted">{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('cache_write_price')" :value="interval.cache_write_price" @input="emitField('cache_write_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div v-if="props.platform !== 'openai'">
          <label :for="fieldId('cache_write_1h_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.cacheWrite1hPriceShort') }} <span class="text-ink-muted">{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('cache_write_1h_price')" :value="interval.cache_write_1h_price" @input="emitField('cache_write_1h_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div v-if="props.platform === 'openai'">
          <label :for="fieldId('cache_write_12h_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.cacheWrite12hPriceShort') }} <span>{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('cache_write_12h_price')" :value="interval.cache_write_12h_price" @input="emitField('cache_write_12h_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <div>
          <label :for="fieldId('cache_read_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.cacheReadPriceShort') }} <span class="text-ink-muted">{{ currency === 'CNY' ? '¥' : '$' }} / 1M token</span></label>
          <input :id="fieldId('cache_read_price')" :value="interval.cache_read_price" @input="emitField('cache_read_price', ($event.target as HTMLInputElement).value)"
            type="number" step="any" min="0" class="input mt-0.5 text-xs" />
        </div>
        <template v-if="enableMultipliers">
          <div>
            <label :for="fieldId('input_multiplier')" class="text-xs text-ink-muted">{{ t('admin.channels.form.inputMultiplier') }}</label>
            <input :id="fieldId('input_multiplier')" :value="interval.input_multiplier" @input="emitField('input_multiplier', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0.000001" class="input mt-0.5 text-xs" />
          </div>
          <div>
            <label :for="fieldId('output_multiplier')" class="text-xs text-ink-muted">{{ t('admin.channels.form.outputMultiplier') }}</label>
            <input :id="fieldId('output_multiplier')" :value="interval.output_multiplier" @input="emitField('output_multiplier', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0.000001" class="input mt-0.5 text-xs" />
          </div>
          <div>
            <label :for="fieldId('cache_write_multiplier')" class="text-xs text-ink-muted">{{ t('admin.channels.form.cacheWriteMultiplier') }}</label>
            <input :id="fieldId('cache_write_multiplier')" :value="interval.cache_write_multiplier" @input="emitField('cache_write_multiplier', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0.000001" class="input mt-0.5 text-xs" />
          </div>
          <div>
            <label :for="fieldId('cache_read_multiplier')" class="text-xs text-ink-muted">{{ t('admin.channels.form.cacheReadMultiplier') }}</label>
            <input :id="fieldId('cache_read_multiplier')" :value="interval.cache_read_multiplier" @input="emitField('cache_read_multiplier', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0.000001" class="input mt-0.5 text-xs" />
          </div>
        </template>
      </div>
    </template>

    <!-- Per-request / Image mode: tier label + context range + price -->
    <div v-else class="pricing-interval-grid grid min-w-0 flex-1 gap-2">
      <div class="min-w-0">
        <label :for="fieldId('tier_label')" class="text-xs text-ink-muted">
          {{ mode === 'image' ? t('admin.channels.form.resolution') : t('admin.channels.form.tierLabel') }}
        </label>
        <input :id="fieldId('tier_label')" :value="interval.tier_label" @input="emitField('tier_label', ($event.target as HTMLInputElement).value)"
          type="text" class="input mt-0.5 text-xs" :placeholder="mode === 'image' ? '1K / 2K / 4K' : ''" />
      </div>
      <div class="min-w-0">
        <label :for="fieldId('min_tokens')" class="text-xs text-ink-muted">{{ t('admin.channels.form.minTokens') }}</label>
        <input :id="fieldId('min_tokens')" :value="interval.min_tokens" @input="emitField('min_tokens', toInt(($event.target as HTMLInputElement).value))"
          type="number" min="0" class="input mt-0.5 text-xs" />
      </div>
      <div class="min-w-0">
        <label :for="fieldId('max_tokens')" class="text-xs text-ink-muted">{{ t('admin.channels.form.maxTokens') }} <span class="text-ink-muted">{{ t('admin.channels.form.inclusive') }}</span></label>
        <input :id="fieldId('max_tokens')" :value="interval.max_tokens ?? ''" @input="emitField('max_tokens', toIntOrNull(($event.target as HTMLInputElement).value))"
          type="number" min="0" class="input mt-0.5 text-xs" :placeholder="'∞'" />
      </div>
      <div class="min-w-0">
        <label :for="fieldId('per_request_price')" class="text-xs text-ink-muted">{{ t('admin.channels.form.perRequestPrice') }} <span v-if="isEmpty" class="text-red-500">*</span> <span class="text-ink-muted">$</span></label>
        <input :id="fieldId('per_request_price')" :value="interval.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
          type="number" step="any" min="0" class="input mt-0.5 text-xs" />
      </div>
    </div>

    <button type="button" @click="emit('remove')"
      :aria-label="t('common.delete')" :title="t('common.delete')"
      class="btn btn-ghost btn-icon mt-4 text-danger">
      <Icon name="x" size="sm" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { IntervalFormEntry } from './types'
import type { BillingMode } from '@/api/admin/channels'

const { t } = useI18n()
const rowId = useId()
const fieldId = (field: keyof IntervalFormEntry) => `${rowId}-${field}`

const props = defineProps<{
  interval: IntervalFormEntry
  mode: BillingMode
  platform?: string
  enableMultipliers?: boolean
  currency?: 'USD' | 'CNY'
}>()

const emit = defineEmits<{
  update: [interval: IntervalFormEntry]
  remove: []
}>()

// 检测所有价格字段是否都为空
const isEmpty = computed(() => {
  const iv = props.interval
  return (iv.input_price == null || iv.input_price === '') &&
    (iv.output_price == null || iv.output_price === '') &&
    (iv.cache_write_price == null || iv.cache_write_price === '') &&
    (iv.cache_write_1h_price == null || iv.cache_write_1h_price === '') &&
    (iv.cache_write_12h_price == null || iv.cache_write_12h_price === '') &&
    (iv.cache_read_price == null || iv.cache_read_price === '') &&
    (iv.input_multiplier == null || iv.input_multiplier === '') &&
    (iv.output_multiplier == null || iv.output_multiplier === '') &&
    (iv.cache_write_multiplier == null || iv.cache_write_multiplier === '') &&
    (iv.cache_read_multiplier == null || iv.cache_read_multiplier === '') &&
    (iv.per_request_price == null || iv.per_request_price === '')
})

function emitField(field: keyof IntervalFormEntry, value: string | number | null) {
  emit('update', { ...props.interval, [field]: value === '' ? null : value })
}

function toInt(val: string): number {
  const n = Math.trunc(Number(val))
  return isNaN(n) ? 0 : n
}

function toIntOrNull(val: string): number | null {
  if (val === '') return null
  const n = Math.trunc(Number(val))
  return isNaN(n) ? null : n
}
</script>

<style scoped>
.pricing-interval-grid {
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 7.5rem), 1fr));
}
</style>
