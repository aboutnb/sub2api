<template>
  <fieldset class="mt-4 min-w-0 space-y-3 border-t border-line pt-4">
    <legend class="pr-3 text-sm font-medium">{{ t('admin.scheduledTests.qualityProbe') }}</legend>
    <p class="text-xs text-ink-muted">{{ t('admin.scheduledTests.qualityProbeHint') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <label class="block text-sm">{{ t('qualityOps.prompt') }}
      <textarea :value="modelValue.prompt" maxlength="32000" rows="3" class="input mt-1 w-full" @input="patch({ prompt: value($event) })" />
    </label>
    <label class="block text-sm">{{ t('qualityOps.answer') }}
      <textarea :value="modelValue.quality?.expected_answer" maxlength="4000" rows="2" class="input mt-1 w-full" @input="quality({ expected_answer: value($event) })" />
    </label>
    <div class="grid gap-3 sm:grid-cols-2">
      <div class="text-sm">
        <div class="mb-1">{{ t('qualityOps.judgeGroup') }}</div>
        <Select :model-value="modelValue.quality?.judge?.group_id ?? 0" :options="groupOptions" :aria-label="t('qualityOps.judgeGroup')" @update:model-value="judge({ group_id: Number($event) })" />
      </div>
      <label class="text-sm">{{ t('qualityOps.judgeModel') }}
        <input :value="modelValue.quality?.judge?.model_id" maxlength="100" class="input mt-1 w-full" @input="judge({ model_id: value($event) })" />
      </label>
    </div>
    <label class="block text-sm">{{ t('qualityOps.judgePrompt') }}
      <textarea :value="modelValue.quality?.judge?.prompt" maxlength="16000" rows="3" class="input mt-1 w-full" @input="judge({ prompt: value($event) })" />
    </label>
  </fieldset>
</template>

<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { useI18n } from 'vue-i18n'
import { getAll } from '@/api/admin/groups'
import type { AdminGroup, PelicanTestConfig, QualityJudgeConfig, QualityPolicy } from '@/types'

const props = defineProps<{ modelValue: PelicanTestConfig }>()
const emit = defineEmits<{ 'update:modelValue': [value: PelicanTestConfig] }>()
const { t } = useI18n()
const groups = ref<AdminGroup[]>([])
const groupOptions = computed<SelectOption[]>(() => [
  { value: 0, label: t('qualityOps.judgeGroup'), disabled: true },
  ...groups.value.map(group => ({ value: group.id, label: group.name })),
])
const error = ref('')
const controller = new AbortController()
const value = (event: Event) => (event.target as HTMLInputElement).value
function patch(update: Partial<PelicanTestConfig>) { emit('update:modelValue', { ...props.modelValue, ...update }) }
function quality(update: Partial<QualityPolicy>) {
  if (props.modelValue.quality) patch({ quality: { ...props.modelValue.quality, ...update } })
}
function judge(update: Partial<QualityJudgeConfig>) {
  if (props.modelValue.quality?.judge) quality({ judge: { ...props.modelValue.quality.judge, ...update } })
}
onMounted(async () => {
  try { groups.value = await getAll(undefined, controller.signal) }
  catch { if (!controller.signal.aborted) error.value = t('admin.scheduledTests.qualityGroupsFailed') }
})
onBeforeUnmount(() => controller.abort())
</script>
