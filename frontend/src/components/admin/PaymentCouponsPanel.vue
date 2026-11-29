<template>
  <section class="min-w-0 border-t border-line pt-5">
    <header class="pb-5">
      <h2 class="font-semibold text-ink-strong dark:text-white">{{ t('admin.settings.coupons.title') }}</h2>
      <p class="mt-1 text-sm text-ink-muted">{{ t('admin.settings.coupons.description') }}</p>
    </header>
    <div class="grid min-w-0 gap-6">
      <div class="min-w-0 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-sm font-semibold">{{ t('admin.settings.coupons.templates') }}</h3>
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="resetForm">{{ t('admin.settings.coupons.newTemplate') }}</button>
        </div>
        <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ error }}</p>
        <p v-if="notice" role="status" class="text-sm text-emerald-700 dark:text-emerald-300">{{ notice }}</p>
        <div tabindex="0" role="region" :aria-label="t('admin.settings.coupons.templates')" class="coupon-table min-w-0 overflow-x-auto overscroll-contain">
          <table v-if="templates.length" class="w-full min-w-[38rem] text-left text-sm">
            <thead class="bg-surface-muted text-xs text-ink-muted dark:bg-canvas">
              <tr>
                <th class="px-3 py-2">{{ t('admin.settings.coupons.name') }}</th>
                <th class="px-3 py-2">{{ t('admin.settings.coupons.rule') }}</th>
                <th class="px-3 py-2">{{ t('admin.settings.coupons.issuedCount') }}</th>
                <th class="px-3 py-2">{{ t('admin.settings.coupons.status') }}</th>
                <th class="px-3 py-2"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="template in templates" :key="template.id" class="border-t border-line dark:border-line">
                <td class="max-w-64 break-words px-3 py-2 font-medium">{{ template.name }}</td>
                <td class="px-3 py-2">{{ t(`admin.settings.coupons.kinds.${template.kind}`) }} · {{ template.value }}{{ template.kind === 'fixed' ? ` ${template.currency}` : '%' }}</td>
                <td class="px-3 py-2 tabular-nums">{{ template.issued_count }}<span v-if="template.max_issues"> / {{ template.max_issues }}</span></td>
                <td class="px-3 py-2">{{ t(template.enabled ? 'common.enabled' : 'common.disabled') }}</td>
                <td class="px-3 py-2 text-right"><button type="button" class="btn btn-ghost btn-inline" :aria-label="`${t('common.edit')} ${template.name}`" @click="editTemplate(template)"><Icon name="edit" size="sm" />{{ t('common.edit') }}</button></td>
              </tr>
            </tbody>
          </table>
          <p v-else class="py-6 text-center text-sm text-ink-muted">{{ t('admin.settings.coupons.empty') }}</p>
        </div>
      </div>

      <div class="grid min-w-0 gap-6 border-t border-line pt-5 xl:grid-cols-2">
        <form class="min-w-0 space-y-3" @submit.prevent="saveTemplate">
          <h3 class="text-sm font-semibold">{{ form.id ? t('admin.settings.coupons.editTemplate') : t('admin.settings.coupons.newTemplate') }}</h3>
          <label class="block"><span class="input-label">{{ t('admin.settings.coupons.name') }}</span><input v-model.trim="form.name" class="input" maxlength="100" required /></label>
          <div class="coupon-fields grid grid-cols-2 gap-3">
            <div class="coupon-select-field"><span class="input-label">{{ t('admin.settings.coupons.kind') }}</span><Select v-model="form.kind" :options="kindOptions" :aria-label="t('admin.settings.coupons.kind')" /></div>
            <div class="coupon-select-field"><span class="input-label">{{ t('admin.settings.coupons.currency') }}</span><Select v-model="form.currency" :options="currencyOptions" :aria-label="t('admin.settings.coupons.currency')" /></div>
            <label class="block"><span class="input-label">{{ t('admin.settings.coupons.minAmount') }}</span><input v-model.number="form.min_amount" class="input" type="number" min="0" step="0.01" /></label>
            <label class="block"><span class="input-label">{{ t('admin.settings.coupons.value') }}</span><input v-model.number="form.value" class="input" type="number" min="0.01" :max="form.kind === 'percent' ? 99.99 : form.kind === 'bonus' ? 1000 : 1000000000" step="0.01" required /></label>
            <label v-if="form.kind !== 'bonus'" class="block"><span class="input-label">{{ t('admin.settings.coupons.maxDiscount') }}</span><input v-model.number="form.max_discount" class="input" type="number" min="0" step="0.01" /></label>
            <label class="block"><span class="input-label">{{ t('admin.settings.coupons.validDays') }}</span><input v-model.number="form.valid_days" class="input" type="number" min="1" max="3650" /></label>
            <label class="block"><span class="input-label">{{ t('admin.settings.coupons.maxIssues') }}</span><input v-model.number="form.max_issues" class="input" type="number" min="0" /></label>
            <label class="block"><span class="input-label">{{ t('admin.settings.coupons.perUserLimit') }}</span><input v-model.number="form.per_user_limit" class="input" type="number" min="0" /></label>
          </div>
          <div class="grid gap-x-5 text-sm sm:grid-cols-2">
            <div class="flex items-center justify-between gap-3"><label for="coupon-stackable">{{ t('admin.settings.coupons.stackable') }}</label><Toggle id="coupon-stackable" v-model="form.stackable" :aria-label="t('admin.settings.coupons.stackable')" /></div>
            <div class="flex items-center justify-between gap-3"><label for="coupon-enabled">{{ t('common.enabled') }}</label><Toggle id="coupon-enabled" v-model="form.enabled" :aria-label="t('common.enabled')" /></div>
          </div>
          <div class="flex gap-2"><button class="btn btn-primary" type="submit" :disabled="busy">{{ busy ? t('common.saving') : t('common.save') }}</button><button v-if="form.id" class="btn btn-secondary" type="button" @click="resetForm">{{ t('common.cancel') }}</button></div>
        </form>

        <form class="min-w-0 space-y-3 border-t border-line pt-5 xl:border-l xl:border-t-0 xl:pl-6 xl:pt-0" @submit.prevent="issueCoupons">
          <h3 class="text-sm font-semibold">{{ t('admin.settings.coupons.issueTitle') }}</h3>
          <div><span class="input-label">{{ t('admin.settings.coupons.template') }}</span><Select :model-value="issueForm.template_id" :options="templateOptions" :aria-label="t('admin.settings.coupons.template')" @update:model-value="issueForm.template_id = Number($event)" /></div>
          <label class="block"><span class="input-label">{{ t('admin.settings.coupons.userIds') }}</span><textarea v-model="issueForm.users" class="input min-h-20" :placeholder="t('admin.settings.coupons.userIdsHint')" required /></label>
          <label class="block max-w-36"><span class="input-label">{{ t('admin.settings.coupons.quantity') }}</span><input v-model.number="issueForm.quantity" class="input" type="number" min="1" max="100" /></label>
          <button class="btn btn-secondary" type="submit" :disabled="busy || !issueForm.template_id">{{ t('admin.settings.coupons.issue') }}</button>
          <p v-if="issuedIds.length" class="break-all font-mono text-xs text-ink-muted" role="status">{{ t('admin.settings.coupons.issuedIds', { ids: issuedIds.join(', ') }) }}</p>
        </form>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { paymentCouponsAdminAPI, type RechargeCouponTemplate } from '@/api/admin/paymentCoupons'

const { t } = useI18n()
const templates = ref<RechargeCouponTemplate[]>([])
const busy = ref(false)
const error = ref('')
const notice = ref('')
const issuedIds = ref<number[]>([])
const currencies = ['USD', 'CNY', 'EUR', 'HKD', 'JPY', 'GBP', 'SGD', 'AUD', 'CAD']
const currencyOptions = currencies.map(value => ({ value, label: value }))
const kindOptions = computed(() => ['fixed', 'percent', 'bonus'].map(value => ({ value, label: t(`admin.settings.coupons.kinds.${value}`) })))
const templateOptions = computed(() => [{ value: 0, label: t('admin.settings.coupons.chooseTemplate'), disabled: true }, ...templates.value.map(template => ({ value: template.id, label: template.name }))])
const emptyTemplate = (): RechargeCouponTemplate => ({ id: 0, name: '', kind: 'fixed', currency: 'USD', min_amount: 20, value: 5, max_discount: 0, valid_days: 30, stackable: false, enabled: true, max_issues: 0, per_user_limit: 0, issued_count: 0 })
const form = reactive<RechargeCouponTemplate>(emptyTemplate())
const issueForm = reactive({ template_id: 0, users: '', quantity: 1 })
const issueRequestID = ref('')
watch(() => [issueForm.template_id, issueForm.users, issueForm.quantity], () => { issueRequestID.value = '' })

function resetForm() { Object.assign(form, emptyTemplate()); error.value = '' }
function editTemplate(template: RechargeCouponTemplate) { Object.assign(form, template); error.value = ''; notice.value = '' }
async function loadTemplates() {
  try { templates.value = (await paymentCouponsAdminAPI.listTemplates()).data }
  catch (cause) { error.value = (cause as { message?: string }).message || t('common.error') }
}
async function saveTemplate() {
  if (busy.value) return
  busy.value = true; error.value = ''; notice.value = ''
  try {
    await paymentCouponsAdminAPI.saveTemplate({ ...form })
    resetForm()
    notice.value = t('admin.settings.coupons.saved')
    await loadTemplates()
  } catch (cause) { error.value = (cause as { message?: string }).message || t('common.error') }
  finally { busy.value = false }
}
async function issueCoupons() {
  if (busy.value) return
  if (!issueForm.template_id) { error.value = t('admin.settings.coupons.chooseTemplate'); return }
  const userIds = [...new Set(issueForm.users.split(/[\s,，;；]+/).map(value => Number(value)).filter(value => Number.isSafeInteger(value) && value > 0))]
  if (!userIds.length) { error.value = t('admin.settings.coupons.invalidUsers'); return }
  busy.value = true; error.value = ''; notice.value = ''; issuedIds.value = []
  try {
    if (!issueRequestID.value) issueRequestID.value = typeof crypto !== 'undefined' && 'randomUUID' in crypto ? crypto.randomUUID() : `coupon-${Date.now()}-${Math.random().toString(36).slice(2)}`
    const response = await paymentCouponsAdminAPI.issue({ template_id: issueForm.template_id, user_ids: userIds, quantity: issueForm.quantity, request_id: issueRequestID.value })
    issuedIds.value = response.data.coupon_ids
    notice.value = t('admin.settings.coupons.issuedSuccess')
    issueRequestID.value = ''
    issueForm.users = ''
    await loadTemplates()
  } catch (cause) { error.value = (cause as { message?: string }).message || t('common.error') }
  finally { busy.value = false }
}

onMounted(() => { void loadTemplates() })
</script>

<style scoped>
.coupon-fields > :is(label, .coupon-select-field) {
  display: flex;
  min-width: 0;
  flex-direction: column;
}

.coupon-fields .input-label {
  flex: 1;
}

.coupon-table:focus-visible {
  outline: 2px solid var(--av-color-focus-ring);
  outline-offset: -2px;
}
</style>
