<template>
  <section class="space-y-4 border-b border-line py-4">
    <h2 class="font-semibold">{{ t('matureProviders.onboard') }}</h2>
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <div class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.platform') }}</span><Select v-model="platform" :options="platformOptions" :aria-label="t('matureProviders.platform')" /></div>
      <div class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.group') }}</span><Select :model-value="group" :options="groupOptions" :aria-label="t('matureProviders.group')" @update:model-value="group = Number($event)" /></div>
      <label class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.accountName') }}</span><input v-model.trim="name" class="input w-full" maxlength="100" /></label>
      <label class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.testModel') }}</span><input v-model.trim="model" class="input w-full" maxlength="200" /></label>
    </div>
    <label class="flex min-h-11 cursor-pointer items-center gap-2 text-sm"><input v-model="managed" type="checkbox" class="h-4 w-4 rounded border-line-strong text-primary-600 focus:ring-primary-500" /> {{ t('matureProviders.useProvider') }}</label>
    <MatureProviderImport v-if="managed" :platform="platform" @select="selection = $event" />
    <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <label class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.url') }}</span><input v-model.trim="url" type="url" class="input w-full" placeholder="https://" /></label>
      <label class="min-w-0 space-y-1.5 text-sm"><span class="block text-ink-muted">{{ t('matureProviders.manualKey') }}</span><input v-model.trim="key" type="password" class="input w-full" autocomplete="new-password" /></label>
    </div>
    <button class="btn btn-primary" :disabled="busy || !name || !group || (managed ? !selection : !key || !url.startsWith('https://'))" @click="create">{{ t('matureProviders.createAccount') }}</button>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <AccountTestModal v-if="created" :show="true" :account="created" @close="created = null" />
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import type { Account } from '@/types'
import MatureProviderImport, { type ProviderSelection } from '@/components/account/MatureProviderImport.vue'
import AccountTestModal from '@/components/admin/account/AccountTestModal.vue'
import Select from '@/components/common/Select.vue'
const props = defineProps<{ groups: number[] }>()
const emit = defineEmits<{ created: [] }>()
const { t } = useI18n()
const platformOptions = ['openai', 'anthropic', 'gemini'].map(value => ({ value, label: value }))
const groupOptions = computed(() => props.groups.map(value => ({ value, label: `#${value}` })))
const group = ref(0), platform = ref('openai'), name = ref(''), url = ref(''), key = ref('')
const model = ref('')
const managed = ref(false), selection = ref<ProviderSelection | null>(null), created = ref<Account | null>(null)
const busy = ref(false), error = ref('')
let operation = ''
watch(() => props.groups, groups => { group.value = groups[0] || 0 }, { immediate: true })
watch([group, platform, name, model, url, key, managed, selection], () => { operation = '' })
async function create() {
  if (busy.value || !props.groups.includes(group.value)) return
  if (!model.value) { error.value = t('matureProviders.testModel'); return }
  busy.value = true; error.value = ''
  operation ||= crypto.randomUUID()
  try {
    const { data } = await apiClient.post<Account>('/admin/accounts', {
      type: 'apikey', name: name.value, verify_supplier_model: model.value, platform: platform.value, group_ids: [group.value], priority: 1, concurrency: 1,
      credentials: managed.value ? {} : { base_url: url.value, api_key: key.value }, ...(managed.value ? selection.value : {}),
    }, { headers: { 'Idempotency-Key': operation } })
    created.value = data; key.value = ''; name.value = ''; operation = ''; emit('created')
  } catch { error.value = t('matureProviders.failed') } finally { busy.value = false }
}
</script>
