<template>
  <section class="mt-3 border-t border-line pt-3 dark:border-line-strong">
    <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
      <div class="min-w-0 flex-1 sm:max-w-2xl">
        <label class="block text-xs font-medium text-ink-muted dark:text-ink-muted">
          {{ t('admin.channels.form.timePricing') }}
        </label>
        <div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
          <div class="min-w-0">
            <label class="block text-xs text-ink-muted">
              {{ t('admin.channels.form.timezone') }}
            </label>
            <Select
              :model-value="modelValue.timezone"
              :options="timezoneOptions"
              :aria-label="t('admin.channels.form.timezone')"
              data-testid="time-pricing-timezone"
              searchable
              creatable
              class="mt-1 w-full"
              @update:model-value="updateTimezone"
            />
          </div>
          <div class="min-w-0">
            <label class="block text-xs text-ink-muted">
              {{ t('admin.channels.form.timePricingDayScope') }}
            </label>
            <Select
              :model-value="modelValue.weekdays_only"
              :options="dayScopeOptions"
              :aria-label="t('admin.channels.form.timePricingDayScope')"
              data-testid="time-pricing-day-scope"
              class="mt-1 w-full"
              @update:model-value="updateDayScope"
            />
          </div>
        </div>
      </div>
      <div class="flex flex-wrap gap-2 self-start sm:self-end">
      <button
        type="button"
        class="btn btn-secondary"
        data-testid="peak-valley-setup"
        :aria-expanded="showPeakValley"
        @click="openPeakValley"
      >
        {{ t('admin.channels.form.peakValleySetup') }}
      </button>
      <button
        type="button"
        class="btn btn-ghost self-start sm:self-end"
        data-testid="add-time-period"
        @click="addPeriod"
      >
        <Icon name="plus" size="sm" />
        {{ t('admin.channels.form.addTimePeriod') }}
      </button>
      </div>
    </div>

    <p class="mt-2 text-xs leading-relaxed text-ink-muted">{{ t('admin.channels.form.timePricingHint') }}</p>
    <div v-if="showPeakValley" class="mt-3 rounded-xl border border-line bg-surface p-4" data-testid="peak-valley-editor">
      <p class="text-sm font-medium text-ink">{{ t('admin.channels.form.peakValleySetup') }}</p>
      <p class="mt-1 text-xs leading-relaxed text-ink-muted">{{ t('admin.channels.form.peakValleyHint') }}</p>
      <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div v-for="field in peakValleyFields" :key="field.key" class="min-w-0">
          <label :for="`${inputIdPrefix}-${field.key}`" class="block text-xs text-ink-muted">{{ t(field.label) }}</label>
          <input
            :id="`${inputIdPrefix}-${field.key}`"
            :value="peakValley[field.key]"
            :type="field.time ? 'time' : 'number'"
            :step="field.time ? '1' : '0.01'"
            :min="field.time ? undefined : '0.01'"
            :data-testid="`peak-valley-${field.key}`"
            class="input mt-1 w-full text-sm"
            @input="peakValley[field.key] = ($event.target as HTMLInputElement).value"
          />
        </div>
      </div>
      <p v-if="peakValleyError" role="alert" class="mt-2 text-xs text-danger">{{ peakValleyError }}</p>
      <p v-if="modelValue.periods.length" class="mt-2 text-xs text-ink-muted">{{ t('admin.channels.form.peakValleyReplaceHint') }}</p>
      <div class="mt-3 flex flex-wrap gap-2">
        <button type="button" class="btn btn-primary" data-testid="apply-peak-valley" :disabled="!!peakValleyError" @click="applyPeakValley">
          {{ t('admin.channels.form.applyPeakValley') }}
        </button>
        <button type="button" class="btn btn-ghost" @click="showPeakValley = false">{{ t('common.cancel') }}</button>
      </div>
    </div>

    <div v-if="modelValue.periods.length > 0" class="mt-3 space-y-3">
      <div
        v-for="(period, index) in modelValue.periods"
        :key="index"
        class="grid grid-cols-1 gap-2 border-t border-line pt-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_auto] sm:items-end dark:border-line-strong"
      >
        <div class="min-w-0">
          <label :for="`${inputIdPrefix}-start-${index}`" class="block text-xs text-ink-muted">
            {{ t('admin.channels.form.startTime') }}
          </label>
          <input
            :id="`${inputIdPrefix}-start-${index}`"
            :value="period.start_time"
            type="text"
            inputmode="numeric"
            maxlength="8"
            placeholder="HH:mm:ss"
            pattern="[0-9]{2}:[0-9]{2}:[0-9]{2}"
            autocomplete="off"
            class="input mt-1 w-full text-sm"
            @input="updatePeriod(index, 'start_time', normalizeClockTime(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="min-w-0">
          <label :for="`${inputIdPrefix}-end-${index}`" class="block text-xs text-ink-muted">
            {{ t('admin.channels.form.endTime') }}
            <span v-if="period.end_time < period.start_time"> · {{ t('admin.channels.form.nextDay') }}</span>
          </label>
          <input
            :id="`${inputIdPrefix}-end-${index}`"
            :value="period.end_time"
            type="text"
            inputmode="numeric"
            maxlength="8"
            placeholder="HH:mm:ss"
            pattern="[0-9]{2}:[0-9]{2}:[0-9]{2}"
            autocomplete="off"
            class="input mt-1 w-full text-sm"
            @input="updatePeriod(index, 'end_time', normalizeClockTime(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="min-w-0">
          <label :for="`${inputIdPrefix}-multiplier-${index}`" class="block text-xs text-ink-muted">
            {{ t('admin.channels.form.multiplier') }}
          </label>
          <input
            :id="`${inputIdPrefix}-multiplier-${index}`"
            :value="period.multiplier"
            type="number"
            min="0.01"
            step="0.01"
            class="input mt-1 w-full text-sm"
            @input="updatePeriod(index, 'multiplier', ($event.target as HTMLInputElement).value)"
            @blur="formatMultiplier(index, ($event.target as HTMLInputElement).value)"
          />
        </div>
        <button
          type="button"
          class="btn btn-ghost btn-icon text-danger"
          :title="t('admin.channels.form.removeTimePeriod')"
          :aria-label="t('admin.channels.form.removeTimePeriod')"
          :data-testid="`remove-time-period-${index}`"
          @click="removePeriod(index)"
        >
          <Icon name="trash" size="sm" />
        </button>
      </div>
    </div>
    <button v-if="modelValue.periods.length" type="button" class="btn btn-ghost mt-2" data-testid="clear-time-pricing" @click="clearPeriods">
      {{ t('admin.channels.form.clearTimePricing') }}
    </button>
  </section>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  COMMON_TIMEZONES,
  formatTimezoneOffset,
  isValidTimePricingMultiplier,
  peakValleyPeriods,
  validateTimePricing,
  type TimePricingFormEntry,
  type TimePricingPeriodFormEntry,
} from './types'

const { t } = useI18n()

const props = defineProps<{ modelValue: TimePricingFormEntry }>()
const emit = defineEmits<{ 'update:modelValue': [value: TimePricingFormEntry] }>()
const inputIdPrefix = `time-pricing-${getCurrentInstance()?.uid}`
const showPeakValley = ref(false)
const peakValley = reactive({ start: '09:00:00', end: '18:00:00', peak: '1.20', valley: '0.80' })
const peakValleyFields = [
  { key: 'start', label: 'admin.channels.form.peakStart', time: true },
  { key: 'end', label: 'admin.channels.form.peakEnd', time: true },
  { key: 'peak', label: 'admin.channels.form.peakMultiplier', time: false },
  { key: 'valley', label: 'admin.channels.form.valleyMultiplier', time: false },
] as const
const clockWithSeconds = (value: string) => /^\d{2}:\d{2}$/.test(value) ? `${value}:00` : value
const peakValleySchedule = computed(() => ({
  ...props.modelValue,
  periods: peakValleyPeriods(clockWithSeconds(peakValley.start), clockWithSeconds(peakValley.end), peakValley.peak, peakValley.valley),
}))
const peakValleyError = computed(() => validateTimePricing(peakValleySchedule.value, t))

function openPeakValley() {
  if (showPeakValley.value) {
    showPeakValley.value = false
    return
  }
  const periods = props.modelValue.periods
  if (periods.length === 2 && periods[0].start_time === periods[1].end_time && periods[0].end_time === periods[1].start_time) {
    const [peak, valley] = [...periods].sort((a, b) => Number(b.multiplier) - Number(a.multiplier))
    Object.assign(peakValley, { start: peak.start_time, end: peak.end_time, peak: String(peak.multiplier), valley: String(valley.multiplier) })
  }
  showPeakValley.value = true
}

function applyPeakValley() {
  if (peakValleyError.value) return
  emit('update:modelValue', peakValleySchedule.value)
  showPeakValley.value = false
}

function clearPeriods() {
  emit('update:modelValue', { ...props.modelValue, periods: [] })
  showPeakValley.value = false
}

const timezoneOptions = COMMON_TIMEZONES.map(value => {
  const offset = formatTimezoneOffset(value)
  return { value, label: offset ? `${value} (${offset})` : value }
})

const dayScopeOptions = computed(() => [
  { value: false, label: t('admin.channels.form.timePricingEveryDay') },
  { value: true, label: t('admin.channels.form.timePricingWeekdaysOnly') },
])

function updateTimezone(value: string | number | boolean | null) {
  emit('update:modelValue', { ...props.modelValue, timezone: String(value ?? '') })
}

function updateDayScope(value: string | number | boolean | null) {
  emit('update:modelValue', { ...props.modelValue, weekdays_only: value === true })
}

function normalizeClockTime(value: string): string {
  const normalized = value.replace(/：/g, ':')
  return normalized === '24:00:00' ? '00:00:00' : normalized
}

function addPeriod() {
  emit('update:modelValue', {
    ...props.modelValue,
    periods: [
      ...props.modelValue.periods,
      { start_time: '', end_time: '', multiplier: '1.00' },
    ],
  })
}

function updatePeriod(index: number, field: keyof TimePricingPeriodFormEntry, value: string) {
  const periods = props.modelValue.periods.map((period, current) =>
    current === index ? { ...period, [field]: value } : period)
  emit('update:modelValue', { ...props.modelValue, periods })
}

function formatMultiplier(index: number, value: string) {
  if (!isValidTimePricingMultiplier(value)) return
  updatePeriod(index, 'multiplier', Number(value).toFixed(2))
}

function removePeriod(index: number) {
  emit('update:modelValue', {
    ...props.modelValue,
    periods: props.modelValue.periods.filter((_period, current) => current !== index),
  })
}
</script>
