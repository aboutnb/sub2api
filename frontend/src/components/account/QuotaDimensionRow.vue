<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed } from 'vue'
import Select from '@/components/common/Select.vue'
import QuotaNotifyToggle from './QuotaNotifyToggle.vue'
import type { QuotaThresholdType, QuotaResetMode } from '@/constants/account'

const { t } = useI18n()

const props = defineProps<{
  dim: 'daily' | 'weekly' | 'total'
  label: string
  limit: number | null
  quotaNotifyGlobalEnabled: boolean
  notifyEnabled: boolean | null
  notifyThreshold: number | null
  notifyThresholdType: QuotaThresholdType | null
  // Reset mode (only for daily/weekly, null for total)
  resetMode: QuotaResetMode | null
  resetHour: number | null
  resetDay: number | null  // weekly only
  resetTimezone: string | null
  hintRolling: string
  hintFixed: string
  // Shared options passed from parent
  hourOptions: number[]
  dayOptions: { value: number; key: string }[]
  timezoneOptions?: string[]
}>()

const emit = defineEmits<{
  'update:limit': [value: number | null]
  'update:notifyEnabled': [value: boolean | null]
  'update:notifyThreshold': [value: number | null]
  'update:notifyThresholdType': [value: QuotaThresholdType | null]
  'update:resetMode': [value: QuotaResetMode | null]
  'update:resetHour': [value: number | null]
  'update:resetDay': [value: number | null]
  'update:resetTimezone': [value: string | null]
}>()

const hasResetMode = props.dim !== 'total'

const onLimitInput = (e: Event) => {
  const raw = (e.target as HTMLInputElement).valueAsNumber
  emit('update:limit', Number.isNaN(raw) ? null : raw)
}

const resetModeOptions = computed(() => [
  { value: 'rolling', label: t('admin.accounts.quotaResetModeRolling') },
  { value: 'fixed', label: t('admin.accounts.quotaResetModeFixed') },
])
const resetDayOptions = computed(() => props.dayOptions.map(day => ({ value: day.value, label: t('admin.accounts.dayOfWeek.' + day.key) })))
const resetHourOptions = computed(() => props.hourOptions.map(hour => ({ value: hour, label: `${String(hour).padStart(2, '0')}:00` })))
const resetTimezoneOptions = computed(() => (props.timezoneOptions || []).map(zone => ({ value: zone, label: `${zone} (${getTimezoneOffsetLabel(zone)})` })))

const onModeChange = (val: string | number | boolean | null) => {
  if (val !== 'fixed' && val !== 'rolling') return
  emit('update:resetMode', val)
  if (val === 'fixed') {
    if (props.resetHour == null) emit('update:resetHour', 0)
    if (props.dim === 'weekly' && props.resetDay == null) emit('update:resetDay', 1)
    if (!props.resetTimezone) emit('update:resetTimezone', 'UTC')
  }
}

function getTimezoneOffsetLabel(tz: string): string {
  try {
    const dtf = new Intl.DateTimeFormat('en-US', { timeZone: tz, timeZoneName: 'shortOffset' })
    const parts = dtf.formatToParts(new Date())
    const tzPart = parts.find(p => p.type === 'timeZoneName')
    return tzPart ? (tzPart.value === 'GMT' ? 'GMT+0' : tzPart.value) : ''
  } catch {
    return ''
  }
}
</script>

<template>
  <div>
    <!-- Title row (only when global notify is enabled) -->
    <div v-if="quotaNotifyGlobalEnabled" class="flex items-center gap-2 mb-1">
      <span class="text-xs font-medium text-ink dark:text-ink-muted flex-1 min-w-0">{{ label }}</span>
      <span v-if="limit && limit > 0" class="text-xs font-medium text-ink dark:text-ink-muted flex-1 min-w-0">{{ t('admin.accounts.quotaNotify.alert') }}</span>
    </div>
    <label v-else class="text-xs font-medium text-ink dark:text-ink-muted mb-1 block">{{ label }}</label>

    <!-- Input row -->
    <div class="flex items-center gap-2">
      <div :class="['relative', quotaNotifyGlobalEnabled ? 'flex-1 min-w-0' : 'flex-1']">
        <span class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-muted dark:text-ink-muted text-sm">$</span>
        <input :value="limit" @input="onLimitInput" type="number" min="0" step="0.01" class="input pl-6 py-1.5 text-sm" :placeholder="t('admin.accounts.quotaLimitPlaceholder')" />
      </div>
      <QuotaNotifyToggle
        v-if="quotaNotifyGlobalEnabled && limit && limit > 0"
        class="flex-1 min-w-0"
        :label="`${label} ${t('admin.accounts.quotaNotify.alert')}`"
        :enabled="notifyEnabled" :threshold="notifyThreshold" :threshold-type="notifyThresholdType"
        @update:enabled="emit('update:notifyEnabled', $event)" @update:threshold="emit('update:notifyThreshold', $event)" @update:threshold-type="emit('update:notifyThresholdType', $event)"
      />
    </div>

    <!-- Reset mode row (daily/weekly only) -->
    <div v-if="hasResetMode" class="query-controls mt-3 grid grid-cols-2 items-end gap-x-3 gap-y-2 sm:grid-cols-4">
      <div class="min-w-0">
        <div class="mb-1 text-xs text-ink-muted">{{ t('admin.accounts.quotaResetMode') }}</div>
        <Select :model-value="resetMode || 'rolling'" :options="resetModeOptions" :aria-label="`${label} ${t('admin.accounts.quotaResetMode')}`" @update:model-value="onModeChange" />
      </div>
      <template v-if="resetMode === 'fixed'">
        <!-- Weekly: day of week selector -->
        <div v-if="dim === 'weekly'" class="min-w-0">
          <div class="mb-1 text-xs text-ink-muted">{{ t('admin.accounts.quotaWeeklyResetDay') }}</div>
          <Select :model-value="resetDay ?? 1" :options="resetDayOptions" :aria-label="`${label} ${t('admin.accounts.quotaWeeklyResetDay')}`" @update:model-value="emit('update:resetDay', Number($event))" />
        </div>
        <div class="min-w-0">
          <div class="mb-1 text-xs text-ink-muted">{{ t('admin.accounts.quotaResetHour') }}</div>
          <Select :model-value="resetHour ?? 0" :options="resetHourOptions" :aria-label="`${label} ${t('admin.accounts.quotaResetHour')}`" @update:model-value="emit('update:resetHour', Number($event))" />
        </div>
        <div v-if="resetTimezoneOptions.length" class="col-span-2 min-w-0" :class="dim === 'weekly' ? 'sm:col-span-1' : ''">
          <div class="mb-1 text-xs text-ink-muted">{{ t('admin.accounts.quotaResetTimezone') }}</div>
          <Select :model-value="resetTimezone || 'UTC'" :options="resetTimezoneOptions" :aria-label="`${label} ${t('admin.accounts.quotaResetTimezone')}`" @update:model-value="emit('update:resetTimezone', String($event))" />
        </div>
      </template>
      <span class="col-span-full text-xs text-ink-muted">
        <template v-if="resetMode === 'fixed'">{{ hintFixed }}</template>
        <template v-else>{{ hintRolling }}</template>
      </span>
    </div>

    <!-- Total dimension hint (no reset mode) -->
    <p v-if="!hasResetMode" class="input-hint mb-0 text-[11px]">{{ hintRolling }}</p>
  </div>
</template>
