<template>
  <section class="mt-5 border-t border-line pt-4 dark:border-line-strong" data-testid="group-anti-distillation">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0">
        <h4 class="text-sm font-medium text-ink-strong dark:text-white">{{ t('admin.groups.antiDistillation.title') }}</h4>
        <p class="mt-1 max-w-2xl text-xs text-ink-muted">{{ t('admin.groups.antiDistillation.description') }}</p>
      </div>
      <button class="btn btn-secondary" type="button" :disabled="busy || loading" @click="save">
        <Icon name="check" size="sm" class="mr-1" />{{ t('common.save') }}
      </button>
    </div>
    <div class="mt-3 flex flex-wrap items-end gap-4">
      <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
        <input v-model="config.enabled" type="checkbox" :disabled="loading || busy" />
        {{ t('admin.groups.antiDistillation.enabled') }}
      </label>
      <label class="block w-36">
        <span class="input-label">{{ t('admin.groups.antiDistillation.pauseMinutes') }}</span>
        <input v-model.number="config.pause_minutes" class="input" type="number" min="1" max="1440" :disabled="loading || busy" />
      </label>
    </div>
    <div class="mt-4 flex flex-wrap items-end gap-4 border-t border-line pt-3 dark:border-line-strong">
      <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
        <input v-model="config.low_token_enabled" type="checkbox" :disabled="loading || busy" />
        {{ t('admin.groups.antiDistillation.lowTokenEnabled') }}
      </label>
      <label class="block w-36">
        <span class="input-label">{{ t('admin.groups.antiDistillation.lowTokenThreshold') }}</span>
        <input v-model.number="config.low_token_threshold" class="input" type="number" min="1" max="1000" :disabled="loading || busy" />
      </label>
      <label class="block w-44">
        <span class="input-label">{{ t('admin.groups.antiDistillation.probeAPIKeyID') }}</span>
        <input v-model.number="config.probe_api_key_id" class="input" type="number" min="0" :disabled="loading || busy" />
      </label>
      <label class="block w-36">
        <span class="input-label">{{ t('admin.groups.antiDistillation.lowTokenSampleCount') }}</span>
        <input v-model.number="config.low_token_sample_count" class="input" type="number" min="5" max="100" :disabled="loading || busy" />
      </label>
      <label class="block w-36">
        <span class="input-label">{{ t('admin.groups.antiDistillation.lowTokenMinSamples') }}</span>
        <input v-model.number="config.low_token_min_samples" class="input" type="number" min="2" :max="config.low_token_sample_count" :disabled="loading || busy" />
      </label>
      <label class="block w-36">
        <span class="input-label">{{ t('admin.groups.antiDistillation.lowTokenWindowMinutes') }}</span>
        <input v-model.number="config.low_token_window_minutes" class="input" type="number" min="1" max="1440" :disabled="loading || busy" />
      </label>
    </div>
    <p v-if="error" class="mt-2 text-sm text-red-600" role="alert">{{ error }}</p>
    <p v-if="saved" class="mt-2 text-sm text-emerald-700" role="status">{{ t('admin.groups.antiDistillation.saved') }}</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupsAPI } from '@/api/admin/groups'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ groupId: number }>()
const { t } = useI18n()
const config = reactive({
  enabled: false,
  pause_minutes: 120,
  low_token_enabled: false,
  low_token_threshold: 100,
  low_token_sample_count: 20,
  low_token_min_samples: 18,
  low_token_window_minutes: 10,
  probe_api_key_id: 0,
})
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const saved = ref(false)

onMounted(async () => {
  try {
    Object.assign(config, await groupsAPI.getAntiDistillation(props.groupId))
  } catch (cause) {
    error.value = (cause as { message?: string }).message || t('common.error')
  } finally {
    loading.value = false
  }
})

async function save() {
  if (busy.value || loading.value) return
  busy.value = true
  error.value = ''
  saved.value = false
  try {
    Object.assign(config, await groupsAPI.saveAntiDistillation(props.groupId, { ...config }))
    saved.value = true
  } catch (cause) {
    error.value = (cause as { message?: string }).message || t('common.error')
  } finally {
    busy.value = false
  }
}
</script>
