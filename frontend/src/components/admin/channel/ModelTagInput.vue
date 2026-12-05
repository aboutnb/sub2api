<template>
  <div>
    <!-- Tags display -->
    <div class="model-tag-field">
      <span
        v-for="(model, idx) in models"
        :key="idx"
        class="model-tag"
      >
        {{ model }}
        <button
          type="button"
          :aria-label="`${t('common.delete')} ${model}`"
          @click="removeModel(idx)"
          class="model-tag-remove"
        >
          <Icon name="x" size="xs" />
        </button>
      </span>
      <input
        ref="inputRef"
        v-model="inputValue"
        type="text"
        class="model-tag-input text-sm placeholder:text-gray-400"
        :placeholder="models.length === 0 ? placeholder : ''"
        @keydown.enter="handleEnter"
        @keydown.tab="handleTab"
        @keydown.backspace="handleBackspace"
        @paste="handlePaste"
        @blur="addModel"
      />
    </div>
    <p class="mt-1 text-xs text-gray-400">
      {{ t('admin.channels.form.modelInputHint', 'Press Enter to add, supports paste for batch import.') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

const props = defineProps<{
  models: string[]
  placeholder?: string
  platform?: string
}>()

const emit = defineEmits<{
  'update:models': [models: string[]]
}>()

const inputValue = ref('')
const inputRef = ref<HTMLInputElement>()

function addModel() {
  const val = inputValue.value.trim()
  if (!val) return
  if (!props.models.includes(val)) {
    emit('update:models', [...props.models, val])
  }
  inputValue.value = ''
}

function handleEnter(event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  addModel()
}

function handleTab(event: KeyboardEvent) {
  if (event.isComposing || !inputValue.value.trim()) return
  event.preventDefault()
  addModel()
}

function removeModel(idx: number) {
  const newModels = [...props.models]
  newModels.splice(idx, 1)
  emit('update:models', newModels)
}

function handleBackspace(event: KeyboardEvent) {
  if (event.isComposing) return
  if (inputValue.value === '' && props.models.length > 0) {
    removeModel(props.models.length - 1)
  }
}

function handlePaste(e: ClipboardEvent) {
  e.preventDefault()
  const text = e.clipboardData?.getData('text') || ''
  const items = text.split(/[,\n;]+/).map(s => s.trim()).filter(Boolean)
  if (items.length === 0) return
  const unique = [...new Set([...props.models, ...items])]
  emit('update:models', unique)
  inputValue.value = ''
}
</script>

<style scoped>
.model-tag-field { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; min-height: 42px; padding: 6px 8px; border: 1px solid var(--av-color-border-default); border-radius: 8px; background: var(--av-color-bg-surface); }
.model-tag-field:focus-within { border-color: var(--av-color-brand-primary); outline: 2px solid var(--av-color-brand-primary-soft); outline-offset: 1px; }
.model-tag { display: inline-flex; align-items: center; gap: 6px; min-width: 0; max-width: 100%; padding: 2px 4px 2px 8px; border-radius: 5px; background: var(--av-color-brand-primary-soft); color: var(--av-color-brand-primary); font-size: 13px; line-height: 24px; overflow-wrap: anywhere; }
.model-tag .model-tag-remove { display: inline-flex; align-items: center; justify-content: center; flex: 0 0 24px; width: 24px; min-width: 24px; height: 24px; min-height: 24px; padding: 0; border: 0; border-radius: 4px; background: transparent; color: inherit; }
.model-tag-remove:hover { background: color-mix(in srgb, var(--av-color-brand-primary) 12%, transparent); }
.model-tag-remove:focus-visible { outline: 2px solid var(--av-color-brand-primary); outline-offset: 1px; }
.model-tag-field .model-tag-input { flex: 1 1 120px; width: 120px; min-width: 0; height: 28px; min-height: 28px; padding: 0 4px; border: 0; border-radius: 0; outline: none; box-shadow: none; background: transparent; color: var(--av-color-text-default); }
</style>
