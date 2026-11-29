<template>
  <section class="space-y-3 border-t border-line pt-4" :aria-label="t('matureProviders.pricingCheck')">
    <button type="button" class="btn btn-ghost btn-sm" :disabled="loading || disabled" @click="check">
      {{ t(loading ? 'matureProviders.pricingChecking' : 'matureProviders.pricingCheck') }}
    </button>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ error }}</p>
    <template v-if="report">
      <p role="status" class="border-l-2 pl-3 text-sm" :class="report.status === 'mismatch' ? 'border-amber-400 text-amber-800 dark:text-amber-200' : 'border-brand text-ink'">
        {{ t(`matureProviders.pricingStatus.${report.status}`, { matched: report.matched, mismatched: report.mismatched, unknown: report.unknown }) }}
      </p>
      <p v-if="report.reason" class="text-sm text-ink-muted">{{ reason(report.reason) }}</p>
      <p class="text-xs text-ink-muted">{{ t('matureProviders.pricingScope') }} {{ new Date(report.checked_at).toLocaleString() }}</p>
      <ul v-if="issues.length" class="pricing-issues max-h-96 divide-y divide-line overflow-y-auto text-sm" tabindex="0" :aria-label="t('matureProviders.pricingDetails')">
        <li v-for="item in issues.slice(0, limit)" :key="JSON.stringify([item.model, item.group])" class="space-y-1 py-3">
          <p class="break-all font-medium">{{ item.model }}<span v-if="item.group" class="font-normal text-ink-muted"> · {{ item.group }}</span></p>
          <p v-for="diff in item.differences" :key="diff.field" class="break-words">
            {{ t(`matureProviders.pricingFields.${diff.field}`) }}:
            {{ t('matureProviders.pricingAmounts', { upstream: format(diff.upstream), baseline: format(diff.default), currency: report.currency }) }}
          </p>
          <p v-if="item.reason" class="text-ink-muted">{{ reason(item.reason) }}</p>
        </li>
      </ul>
      <button v-if="issues.length > limit" type="button" class="btn btn-ghost btn-sm" @click="limit += 10">{{ t('matureProviders.pricingMore', { count: issues.length - limit }) }}</button>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { checkProviderPricing, type ProviderPricingReport } from '@/api/admin/matureProviders'

const props = defineProps<{ providerId: number; revision: number; disabled?: boolean }>()
const { t, te } = useI18n()
const loading = ref(false), error = ref(''), report = ref<ProviderPricingReport | null>(null), limit = ref(10)
const issues = computed(() => report.value?.models.filter(m => m.status !== 'match') ?? [])
const lifetime = new AbortController()
function reason(code: string) { const key = `matureProviders.pricingReasons.${code}`; return t(te(key) ? key : 'matureProviders.pricingReasons.unavailable') }
function format(value: number) { return Number(value.toPrecision(10)).toString() }
async function check() {
  if (loading.value || props.disabled || lifetime.signal.aborted) return
  loading.value = true; error.value = ''; report.value = null; limit.value = 10
  try {
    const next = await checkProviderPricing(props.providerId, lifetime.signal)
    if (!lifetime.signal.aborted) {
      if (next.provider_revision !== props.revision) error.value = t('matureProviders.conflict')
      else report.value = next
    }
  } catch (e) {
    if (!lifetime.signal.aborted) error.value = t((e as { status?: number })?.status === 409 ? 'matureProviders.conflict' : 'matureProviders.pricingReasons.unavailable')
  } finally { loading.value = false }
}
onBeforeUnmount(() => lifetime.abort())
</script>

<style scoped>
.pricing-issues:focus-visible {
  outline: 2px solid var(--av-color-action);
  outline-offset: 3px;
}
</style>
