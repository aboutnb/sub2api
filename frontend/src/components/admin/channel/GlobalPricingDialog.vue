<template>
  <BaseDialog :show="show" :title="t('admin.channels.globalPricing.title')" width="wide" @close="!saving && emit('close')">
    <p class="mb-4 text-sm text-ink-muted">{{ t('admin.channels.globalPricing.hint') }}</p>
    <p v-if="error" role="alert" class="mb-4 border-l-2 border-red-400 pl-3 text-sm text-red-600 dark:text-red-300">{{ error }}</p>
    <div v-if="loading" role="status">{{ t('common.loading') }}</div>
    <form v-else-if="loaded" id="global-pricing-form" class="query-controls space-y-4" @submit.prevent="save">
      <fieldset :disabled="saving" class="space-y-4">
        <p v-if="!entries.length" class="text-sm text-ink-muted">{{ t('admin.channels.globalPricing.empty') }}</p>
        <div v-for="(entry, index) in entries" :key="entry.key" class="border-b border-line pb-5">
          <div class="mb-4 flex items-end justify-between gap-3">
            <label class="min-w-0 flex-1 text-sm">
              {{ t('admin.channels.globalPricing.model') }}
              <input v-model.trim="entry.model" required class="input mt-1" :aria-label="t('admin.channels.globalPricing.model')" />
            </label>
            <button type="button" class="btn btn-ghost btn-icon shrink-0 text-danger" :aria-label="`${t('common.delete')} ${entry.model || index + 1}`" :title="t('common.delete')" @click="entries.splice(index, 1)">
              <Icon name="trash" size="sm" />
            </button>
          </div>
          <div class="pricing-fields grid gap-4 sm:grid-cols-3">
            <div class="pricing-mode text-sm">
              <span>{{ t('admin.channels.form.billingMode') }}</span>
              <Select v-model="entry.mode" :options="billingModeOptions" :disabled="saving" :aria-label="t('admin.channels.form.billingMode')" />
            </div>
            <template v-if="entry.mode === 'token'">
              <label v-for="field in tokenFields" :key="field" class="text-sm">
                {{ t(`admin.channels.globalPricing.${field}`) }} ($ / 1M tokens)
                <input v-model="entry[field]" type="number" min="0" step="any" :required="field === 'input_price' || field === 'output_price'" class="input mt-1" />
              </label>
            </template>
            <label v-else class="text-sm">{{ t(entry.mode === 'video' ? 'admin.channels.globalPricing.perSecond' : 'admin.channels.globalPricing.perUnit') }}
              <input v-model="entry.per_request_price" type="number" min="0" step="any" required class="input mt-1" />
            </label>
          </div>
        </div>
        <button type="button" class="btn btn-ghost" @click="add"><Icon name="plus" size="sm" class="mr-1.5" />{{ t('common.add') }}</button>
      </fieldset>
    </form>
    <template #footer>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="emit('close')">{{ t('common.cancel') }}</button>
      <button type="submit" form="global-pricing-form" class="btn btn-primary" :disabled="saving || loading || !loaded">{{ t(saving ? 'common.saving' : 'common.save') }}</button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import channelsAPI, { type BillingMode, type ChannelModelPricing } from '@/api/admin/channels'
import { useAppStore } from '@/stores/app'
import { perTokenToMTok, mTokToPerToken } from './types'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const { t } = useI18n()
const billingModeOptions = computed(() => [
  { value: 'token', label: t('admin.channels.billingMode.token') },
  { value: 'per_request', label: t('admin.channels.billingMode.perRequest') },
  { value: 'image', label: t('admin.channels.billingMode.image') },
  { value: 'video', label: t('admin.channels.billingMode.video') },
])
const app = useAppStore()
const tokenFields = ['input_price', 'output_price', 'cache_write_price', 'cache_write_1h_price', 'cache_write_12h_price', 'cache_read_price', 'image_input_price', 'image_output_price'] as const
type PriceField = typeof tokenFields[number]
type Entry = Record<PriceField, number | string | null> & { key: number; model: string; mode: BillingMode; per_request_price: number | string | null; original?: ChannelModelPricing }
const entries = ref<Entry[]>([])
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const error = ref('')
let sequence = 0
let loadVersion = 0
function add() {
  entries.value.push({ key: sequence++, model: '', mode: 'token', per_request_price: null,
    ...Object.fromEntries(tokenFields.map(field => [field, null])) } as Entry)
}
function errorMessage(err: unknown): string {
  return (err as { response?: { data?: { message?: string } } }).response?.data?.message || t('admin.channels.globalPricing.error')
}
watch(() => props.show, async (show) => {
  const version = ++loadVersion
  if (!show) return
  loading.value = true
  loaded.value = false
  error.value = ''
  try {
    const data = await channelsAPI.getGlobalPricing()
    if (version !== loadVersion) return
    entries.value = data.pricing.flatMap(p => p.models.map(model => ({
      key: sequence++, model, mode: p.billing_mode, per_request_price: p.per_request_price,
      original: p,
      ...Object.fromEntries(tokenFields.map(field => [field, perTokenToMTok(p[field])]))
    } as Entry)))
    loaded.value = true
  } catch (err) { if (version === loadVersion) error.value = errorMessage(err) }
  finally { if (version === loadVersion) loading.value = false }
}, { immediate: true })

async function save() {
  if (saving.value || !loaded.value) return
  error.value = ''
  const names = entries.value.map(e => e.model.trim().toLowerCase())
  if (names.some(name => !name || name.includes('*')) || new Set(names).size !== names.length) {
    error.value = t('admin.channels.globalPricing.invalidModels')
    return
  }
  for (const entry of entries.value) {
    const required = entry.mode === 'token' ? [entry.input_price, entry.output_price] : [entry.per_request_price]
    const prices = entry.mode === 'token' ? tokenFields.map(field => entry[field]) : required
    if (required.some(value => value == null || value === '') || prices.some(value => value != null && value !== '' && (!Number.isFinite(Number(value)) || Number(value) < 0))) {
      error.value = t('admin.channels.globalPricing.invalidPrices')
      return
    }
  }
  const pricing = entries.value.map((e, index) => ({
    ...e.original, platform: '', models: [names[index]], billing_mode: e.mode,
    ...Object.fromEntries(tokenFields.map(field => [field, e.mode === 'token' ? mTokToPerToken(e[field]) : null])),
    per_request_price: e.mode === 'token' ? null : Number(e.per_request_price), intervals: [], time_pricing: null
  } as ChannelModelPricing))
  saving.value = true
  try {
    await channelsAPI.saveGlobalPricing(pricing)
    app.showSuccess(t('admin.channels.globalPricing.saved'))
    emit('saved')
    emit('close')
  } catch (err) { error.value = errorMessage(err) }
  finally { saving.value = false }
}
</script>

<style scoped>
.pricing-fields > :is(label, .pricing-mode) {
  display: flex;
  min-width: 0;
  flex-direction: column;
}
.pricing-fields > label > input,
.pricing-fields > .pricing-mode > :deep(.relative) {
  margin-top: auto;
}
.pricing-fields > :is(label, .pricing-mode) {
  row-gap: 6px;
}
</style>
