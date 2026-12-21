<template>
  <div class="channel-price-card" :class="{ 'channel-price-card--open': !collapsed }">
    <!-- Collapsed summary header (clickable) -->
    <div class="flex items-center gap-2">
    <button
      type="button"
      class="price-card-toggle flex min-w-0 flex-1 cursor-pointer select-none items-center gap-2 text-left"
      :aria-expanded="!collapsed"
      @click="collapsed = !collapsed"
    >
      <Icon
        :name="collapsed ? 'chevronRight' : 'chevronDown'"
        size="sm"
        :stroke-width="2"
        class="flex-shrink-0 text-gray-400 transition-transform duration-200"
      />

      <!-- Summary: model tags + billing badge -->
      <div class="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
        <!-- Compact model tags (show first 3) -->
        <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1">
          <span
            v-for="(m, i) in entry.models.slice(0, 3)"
            :key="i"
            class="price-card-model"
          >
            {{ m }}
          </span>
          <span
            v-if="entry.models.length > 3"
            class="whitespace-nowrap text-xs text-gray-400"
          >
            +{{ entry.models.length - 3 }}
          </span>
          <span
            v-if="entry.models.length === 0"
            class="text-xs italic text-gray-400"
          >
            {{ t('admin.channels.form.noModels') }}
          </span>
        </div>

        <!-- Billing mode badge -->
        <span
          class="flex-shrink-0 rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
        >
          {{ billingModeLabel }}
        </span>
      </div>

    </button>

      <!-- Remove button (always visible, stop propagation) -->
      <button
        type="button"
        :aria-label="t('common.delete')"
        @click.stop="emit('remove')"
        class="price-card-remove flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg text-gray-400 hover:bg-red-50 hover:text-red-500 dark:hover:bg-red-900/20"
      >
        <Icon name="trash" size="sm" />
      </button>
    </div>

    <!-- Expandable content with transition -->
    <div
      class="collapsible-content"
      :class="{ 'collapsible-content--collapsed': collapsed }"
      :inert="collapsed ? true : undefined"
    >
      <div class="collapsible-inner">
        <!-- Header: Models + Billing Mode -->
        <div class="price-card-models flex flex-col items-stretch gap-3 sm:flex-row sm:items-start">
          <div class="min-w-0 flex-1">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.models') }} <span class="text-red-500">*</span>
            </label>
            <ModelTagInput
              :models="entry.models"
              :platform="props.platform"
              @update:models="onModelsUpdate($event)"
              :placeholder="t('admin.channels.form.modelsPlaceholder')"
              class="mt-1"
            />
          </div>
          <div class="w-full sm:w-48">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.billingMode') }}
            </label>
            <Select
              :modelValue="entry.billing_mode"
              @update:modelValue="emit('update', {
                ...entry,
                billing_mode: $event as BillingMode,
                intervals: [],
                time_pricing: { ...entry.time_pricing, periods: [] },
              })"
              :options="billingModeOptions"
              class="mt-1"
            />
          </div>
        </div>

        <div v-if="enablePublicPricing" class="flex items-center justify-between gap-4 rounded-xl border border-primary-100 bg-primary-50/60 p-3 dark:border-primary-900/40 dark:bg-primary-900/10">
          <div class="min-w-0">
            <p class="text-sm font-medium text-gray-800 dark:text-gray-100">{{ t('admin.channels.form.publishCustomPrice') }}</p>
            <p class="mt-1 text-xs leading-relaxed text-gray-500 dark:text-gray-400">{{ t(entry.publish_custom_price ? 'admin.channels.form.publishCustomPriceOn' : 'admin.channels.form.publishCustomPriceOff') }}</p>
          </div>
          <Toggle :model-value="entry.publish_custom_price ?? false" :aria-label="t('admin.channels.form.publishCustomPrice')"
            @update:model-value="emit('update', { ...entry, publish_custom_price: $event })" />
        </div>

        <!-- Token mode -->
        <div v-if="entry.billing_mode === 'token'">
          <!-- Default prices (fallback when no interval matches) -->
          <div class="pricing-section-heading">
            {{ t('admin.channels.form.defaultPrices') }}
            <span class="pricing-unit">$/MTok</span>
          </div>
          <div class="pricing-default-grid">
            <fieldset class="price-field-group price-field-group--primary">
              <legend>{{ t('admin.channels.form.tokenPrices') }}</legend>
              <div class="price-field-grid">
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.inputPrice') }}</label>
              <input :value="entry.input_price" @input="emitField('input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.outputPrice') }}</label>
              <input :value="entry.output_price" @input="emitField('output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
              </div>
            </fieldset>
            <fieldset class="price-field-group">
              <legend>{{ t('admin.channels.form.cachePrices') }}</legend>
              <div class="price-field-grid price-field-grid--cache">
            <div>
              <label class="text-xs text-gray-400">{{ t(props.platform === 'openai' ? 'admin.channels.form.cacheWrite30mPrice' : 'admin.channels.form.cacheWrite5mPrice') }}</label>
              <input :value="entry.cache_write_price" @input="emitField('cache_write_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div v-if="props.platform !== 'openai'">
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.cacheWrite1hPrice') }}</label>
              <input :value="entry.cache_write_1h_price" @input="emitField('cache_write_1h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div v-if="props.platform === 'openai'">
              <label class="text-xs text-gray-400" :title="t('admin.channels.form.cacheWrite12hHint')">{{ t('admin.channels.form.cacheWrite12hPrice') }}</label>
              <input :value="entry.cache_write_12h_price" @input="emitField('cache_write_12h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.cacheReadPrice') }}</label>
              <input :value="entry.cache_read_price" @input="emitField('cache_read_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
              </div>
            </fieldset>
            <fieldset class="price-field-group">
              <legend>{{ t('admin.channels.form.imagePrices') }}</legend>
              <div class="price-field-grid">
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.imageInputPrice') }}</label>
              <input :value="entry.image_input_price" @input="emitField('image_input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.imageTokenPrice') }}</label>
              <input :value="entry.image_output_price" @input="emitField('image_output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
              </div>
            </fieldset>
          </div>

          <div v-if="enableTierMultipliers" class="pricing-multipliers">
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.fastMultiplier') }}</label>
              <input :value="entry.fast_multiplier" @input="emitField('fast_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
            <div>
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.flexMultiplier') }}</label>
              <input :value="entry.flex_multiplier" @input="emitField('flex_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
            <div v-if="props.platform === 'openai'">
              <label class="text-xs text-gray-400">{{ t('admin.channels.form.ultrafastMultiplier') }}</label>
              <input :value="entry.ultrafast_multiplier" @input="emitField('ultrafast_multiplier', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0.000001" class="input mt-0.5 text-sm" :placeholder="t('admin.channels.form.multiplierPlaceholder')" />
            </div>
          </div>

          <!-- Channel token intervals; the group long-context toggle controls whether tiers apply. -->
          <div v-if="!hideTokenIntervals" class="pricing-intervals">
            <div class="flex items-center justify-between">
              <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
                {{ t('admin.channels.form.intervals') }}
                <span class="ml-1 font-normal text-gray-400">(min, max]</span>
              </label>
              <button type="button" @click="addInterval" class="text-xs text-primary-600 hover:text-primary-700">
                + {{ t('admin.channels.form.addInterval') }}
              </button>
            </div>
            <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
              <IntervalRow
                v-for="(iv, idx) in entry.intervals"
                :key="idx"
                :interval="iv"
                :platform="props.platform"
                :mode="entry.billing_mode"
                :enable-multipliers="enableTierMultipliers"
                @update="updateInterval(idx, $event)"
                @remove="removeInterval(idx)"
              />
            </div>
          </div>

          <TimePricingSection
            v-if="enableTimePricing"
            :model-value="entry.time_pricing"
            @update:model-value="emit('update', { ...entry, time_pricing: $event })"
          />
        </div>

        <!-- Per-request mode -->
        <div v-else-if="entry.billing_mode === 'per_request'">
          <!-- Default per-request price -->
          <label class="mt-3 block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ toolUnit ? t('admin.channels.form.defaultPrices') : t('admin.channels.form.defaultPerRequestPrice') }}
            <span class="ml-1 font-normal text-gray-400">$ {{ toolUnit ? t(`modelPlaza.table.${toolUnit.suffix}`) : '' }}</span>
          </label>
          <div class="mt-1 w-48">
            <input :value="entry.per_request_price" :aria-label="billingModeLabel" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="input text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>

          <!-- Tiers -->
          <template v-if="!toolUnit">
          <div class="mt-3 flex items-center justify-between">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.requestTiers') }}
            </label>
            <button type="button" @click="addInterval" class="text-xs text-primary-600 hover:text-primary-700">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
          <div v-else class="mt-2 rounded border border-dashed border-gray-300 p-3 text-center text-xs text-gray-400 dark:border-dark-500">
            {{ t('admin.channels.form.noTiersYet') }}
          </div>
          </template>
        </div>

        <!-- Image/video mode -->
        <div v-else-if="entry.billing_mode === 'image' || entry.billing_mode === 'video'">
          <!-- Default image price (per-request, same as per_request mode) -->
          <label class="mt-3 block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ entry.billing_mode === 'video' ? t('admin.channels.form.defaultVideoPrice') : t('admin.channels.form.defaultImagePrice') }}
            <span class="ml-1 font-normal text-gray-400">$</span>
          </label>
          <div class="mt-1 w-48">
            <input :value="entry.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="input text-sm" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>

          <!-- Image tiers -->
          <div class="mt-3 flex items-center justify-between">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ entry.billing_mode === 'video' ? t('admin.channels.form.videoTiers') : t('admin.channels.form.imageTiers') }}
            </label>
            <button type="button" @click="addMediaTier" class="text-xs text-primary-600 hover:text-primary-700">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="mt-2 space-y-2">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
        </div>

        <div class="mt-3 border-t border-gray-200 pt-3 dark:border-dark-600" data-testid="reasoning-effort-multipliers">
          <div class="flex items-center justify-between gap-2">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.reasoningEffortMultipliers') }}
            </label>
            <button
              v-if="Object.keys(entry.reasoning_effort_multipliers || {}).length"
              type="button"
              class="text-xs text-gray-500 hover:text-red-500"
              @click="emit('update', { ...entry, reasoning_effort_multipliers: null })"
            >
              {{ t('admin.channels.form.clearReasoningEffortMultipliers') }}
            </button>
          </div>
          <p class="mt-1 text-xs text-gray-400">{{ t('admin.channels.form.reasoningEffortMultipliersHint') }}</p>
          <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-7">
            <label v-for="effort in REASONING_EFFORT_LEVELS" :key="effort" class="text-xs text-gray-500 dark:text-gray-400">
              {{ effort }}
              <input
                :value="entry.reasoning_effort_multipliers?.[effort]"
                :aria-label="t('admin.channels.form.reasoningEffortMultiplierLabel', { effort })"
                :aria-invalid="!isValidPositiveMultiplier(entry.reasoning_effort_multipliers?.[effort])"
                :data-reasoning-effort="effort"
                @input="updateReasoningEffortMultiplier(effort, ($event.target as HTMLInputElement).value)"
                type="number"
                step="any"
                min="0"
                class="input mt-0.5 text-sm"
                :placeholder="t('admin.channels.form.reasoningEffortMultiplierDefault')"
              />
            </label>
          </div>
          <p v-if="reasoningEffortMultiplierError" role="alert" class="mt-1 text-xs text-red-500">
            {{ reasoningEffortMultiplierError }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import IntervalRow from './IntervalRow.vue'
import ModelTagInput from './ModelTagInput.vue'
import TimePricingSection from './TimePricingSection.vue'
import type { PricingFormEntry, IntervalFormEntry } from './types'
import { perTokenToMTok, isValidPositiveMultiplier, validateReasoningEffortMultipliers } from './types'
import { REASONING_EFFORT_LEVELS, type ReasoningEffortLevel } from '@/constants/channel'
import type { BillingMode } from '@/api/admin/channels'
import channelsAPI from '@/api/admin/channels'
import { deepSeekToolUnit } from '@/utils/deepseekToolPricing'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  entry: PricingFormEntry
  platform?: string
  hideTokenIntervals?: boolean
  enableTimePricing?: boolean
  enablePublicPricing?: boolean
  enableTierMultipliers?: boolean
}>(), {
  hideTokenIntervals: false,
  enableTimePricing: false,
  enablePublicPricing: false,
  enableTierMultipliers: false,
})

const emit = defineEmits<{
  update: [entry: PricingFormEntry]
  remove: []
}>()

// Collapse state: entries with existing models default to collapsed
const collapsed = ref(props.entry.models.length > 0)
const toolUnit = computed(() => {
  const units = props.entry.models.map(deepSeekToolUnit)
  return units.length && units[0] && units.every(unit => unit?.suffix === units[0]?.suffix) ? units[0] : undefined
})

const billingModeOptions = computed(() => [
  { value: 'token', label: t('admin.channels.billingMode.token') },
  { value: 'per_request', label: toolUnit.value ? t(`modelPlaza.table.${toolUnit.value.label}`) : t('admin.channels.billingMode.perRequest') },
  { value: 'image', label: t('admin.channels.billingMode.image') },
  { value: 'video', label: t('admin.channels.billingMode.video') }
])

const billingModeLabel = computed(() => {
  const opt = billingModeOptions.value.find(o => o.value === props.entry.billing_mode)
  return opt ? opt.label : props.entry.billing_mode
})

const reasoningEffortMultiplierError = computed(() =>
  validateReasoningEffortMultipliers(props.entry.reasoning_effort_multipliers, t)
)

function updateReasoningEffortMultiplier(effort: ReasoningEffortLevel, value: string) {
  const multipliers = { ...props.entry.reasoning_effort_multipliers }
  if (value === '') delete multipliers[effort]
  else multipliers[effort] = value
  emit('update', {
    ...props.entry,
    reasoning_effort_multipliers: Object.keys(multipliers).length ? multipliers : null,
  })
}

function emitField(field: keyof PricingFormEntry, value: string) {
  emit('update', { ...props.entry, [field]: value === '' ? null : value })
}

function addInterval() {
  const intervals = [...(props.entry.intervals || [])]
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    input_multiplier: null, output_multiplier: null,
    cache_write_multiplier: null, cache_read_multiplier: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function addMediaTier() {
  const intervals = [...(props.entry.intervals || [])]
  const labels = props.entry.billing_mode === 'video'
    ? ['480p', '720p', '1080p']
    : ['1K', '2K', '4K', '8K', 'HD']
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: labels[intervals.length] || '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    input_multiplier: null, output_multiplier: null,
    cache_write_multiplier: null, cache_read_multiplier: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function updateInterval(idx: number, updated: IntervalFormEntry) {
  const intervals = [...(props.entry.intervals || [])]
  intervals[idx] = updated
  emit('update', { ...props.entry, intervals })
}

function removeInterval(idx: number) {
  const intervals = [...(props.entry.intervals || [])]
  intervals.splice(idx, 1)
  emit('update', { ...props.entry, intervals })
}

let priceLookupVersion = 0
function hasConfiguredPrice(e: PricingFormEntry): boolean {
  return [e.input_price, e.output_price, e.cache_write_price, e.cache_write_1h_price,
    e.cache_write_12h_price, e.cache_read_price, e.per_request_price,
    e.image_input_price, e.image_output_price].some(value => value != null && value !== '')
}

async function onModelsUpdate(newModels: string[]) {
  const lookupVersion = ++priceLookupVersion
  const oldModels = props.entry.models
  emit('update', { ...props.entry, models: newModels })

  // 仅在「空条目首次加入单个模型」时自动填充默认价：
  // 条目已有模型时（即使价格留空、按各模型的官方默认价回退）追加模型不应改写整条价格，
  // 一次加入多个模型也不应把第一个模型的价格套用到整条，否则条目内所有模型都会被静默改价。
  const addedModels = newModels.filter(m => !oldModels.includes(m))
  if (oldModels.length !== 0 || addedModels.length !== 1) return

  // 检查是否所有价格字段都为空
  if (hasConfiguredPrice(props.entry)) return

  // 查询第一个新增模型的默认价格
  try {
    const result = await channelsAPI.getModelDefaultPricing(addedModels[0])
    if (lookupVersion !== priceLookupVersion || hasConfiguredPrice(props.entry)) return
    if (result.found) {
      if (result.billing_mode === 'per_request' && result.per_request_price != null) {
        emit('update', { ...props.entry, models: newModels, billing_mode: 'per_request', per_request_price: result.per_request_price })
        return
      }
      emit('update', {
        ...props.entry,
        models: newModels,
        input_price: perTokenToMTok(result.input_price ?? null),
        output_price: perTokenToMTok(result.output_price ?? null),
        cache_write_price: perTokenToMTok(result.cache_write_price ?? null),
        cache_write_1h_price: perTokenToMTok(result.cache_write_1h_price ?? null),
        cache_write_12h_price: perTokenToMTok(result.cache_write_12h_price ?? null),
        cache_read_price: perTokenToMTok(result.cache_read_price ?? null),
        image_input_price: perTokenToMTok(result.image_input_price ?? null),
        image_output_price: perTokenToMTok(result.image_output_price ?? null),
        reasoning_effort_multipliers: props.entry.reasoning_effort_multipliers ?? result.reasoning_effort_multipliers ?? null,
      })
    }
  } catch {
    // 查询失败不影响用户操作
  }
}
</script>

<style scoped>
.channel-price-card {
  padding: 8px 16px 12px;
  border: 1px solid var(--av-color-border-default);
  border-radius: 14px;
  background: var(--av-color-bg-surface);
}
.channel-price-card--open { border-color: color-mix(in srgb, var(--av-color-brand-primary) 35%, var(--av-color-border-default)); }
.price-card-toggle { min-height: 40px; border-radius: 6px; }
.price-card-model { min-width: 0; overflow-wrap: anywhere; font-size: 13px; font-weight: 600; color: var(--av-color-text-strong); }
.price-card-model + .price-card-model::before { content: '/'; margin-right: 4px; color: var(--av-color-text-muted); }
.price-card-models { margin-top: 8px; padding-top: 16px; border-top: 1px solid var(--av-color-border-default); }
.price-card-toggle:focus-visible, .price-card-remove:focus-visible { outline: 2px solid var(--av-color-brand-primary); outline-offset: 2px; }
.channel-price-card :deep(.input), .channel-price-card :deep(.select-trigger) {
  min-height: 40px;
  border-color: var(--av-color-border-default);
  background: var(--av-color-bg-surface);
  border-radius: 8px;
  box-shadow: none;
}
.channel-price-card :deep(label) { color: var(--av-color-text-muted); line-height: 1.6; }
.pricing-section-heading { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 20px 0 10px; font-size: 12px; font-weight: 600; color: var(--av-color-text-muted); }
.pricing-unit { padding: 2px 6px; border-radius: 4px; background: var(--av-color-brand-primary-soft); color: var(--av-color-brand-primary); font-size: 11px; font-weight: 500; }
.pricing-default-grid { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) minmax(0, 2fr); gap: 12px; }
.price-field-group { min-width: 0; padding: 10px 12px 12px; border: 1px solid var(--av-color-border-default); border-radius: 10px; }
.price-field-group--primary { background: color-mix(in srgb, var(--av-color-brand-primary-soft) 45%, var(--av-color-bg-surface)); }
.price-field-group legend { padding: 0 5px; font-size: 11px; font-weight: 600; color: var(--av-color-text-muted); }
.price-field-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.price-field-grid--cache { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.price-field-grid > div { min-width: 0; }
.price-field-grid label { display: block; font-size: 11px; }
.price-field-grid input { font-variant-numeric: tabular-nums; padding-inline: 10px; }
.pricing-multipliers { display: grid; grid-template-columns: repeat(auto-fit, minmax(130px, 200px)); gap: 12px; margin-top: 16px; }
.pricing-intervals { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--av-color-border-default); }
@media (max-width: 1023px) {
  .pricing-default-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .price-field-group:nth-child(2) { grid-column: 1 / -1; grid-row: 2; }
}
@media (max-width: 479px) {
  .channel-price-card { padding-inline: 12px; }
  .pricing-default-grid { grid-template-columns: minmax(0, 1fr); }
  .price-field-group:nth-child(2) { grid-column: auto; grid-row: auto; }
  .price-field-grid--cache { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .pricing-multipliers { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

.collapsible-content {
  display: grid;
  grid-template-rows: 1fr;
  transition: grid-template-rows 0.25s ease;
}

.collapsible-content--collapsed {
  grid-template-rows: 0fr;
}

.collapsible-inner {
  overflow: hidden;
}
@media (prefers-reduced-motion: reduce) { .collapsible-content { transition: none; } }
</style>
