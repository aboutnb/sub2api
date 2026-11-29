<template>
  <button
    ref="importTriggerRef"
    type="button"
    class="btn btn-ghost btn-sm"
    :aria-expanded="showImportPanel"
    :aria-controls="showImportPanel ? importPanelId : undefined"
    @click="toggleImportPanel"
  >
    {{ t('admin.accounts.headerOverride.importJson') }}
  </button>
  <button
    type="button"
    class="btn btn-ghost btn-sm"
    :disabled="!hasNamedRows"
    @click="copyAsJson"
  >
    {{ t('admin.accounts.headerOverride.copyJson') }}
  </button>

  <div v-if="showImportPanel" :id="importPanelId" ref="importPanelRef" class="w-full min-w-0 space-y-2" @keydown.esc.stop="closeImportPanel">
    <textarea
      ref="importTextareaRef"
      v-model="importText"
      rows="5"
      class="input font-mono text-xs"
      :aria-label="t('admin.accounts.headerOverride.importJson')"
      :placeholder="IMPORT_JSON_PLACEHOLDER"
    ></textarea>
    <div class="flex flex-wrap gap-2">
      <button
        type="button"
        class="btn btn-primary btn-sm"
        @click="applyImport"
      >
        {{ t('admin.accounts.headerOverride.importJsonApply') }}
      </button>
      <button
        type="button"
        class="btn btn-ghost btn-sm"
        @click="closeImportPanel"
      >
        {{ t('admin.accounts.headerOverride.importJsonCancel') }}
      </button>
    </div>
    <p class="text-xs text-ink-muted dark:text-ink-muted">
      {{ t('admin.accounts.headerOverride.importJsonHint') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import {
  parseHeaderOverridesJson,
  serializeHeaderOverrideRows,
  type HeaderOverrideRow
} from './credentialsBuilder'

const props = defineProps<{
  rows: HeaderOverrideRow[]
}>()

const emit = defineEmits<{
  (e: 'update:rows', rows: HeaderOverrideRow[]): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

// JSON 示例语言中立，且花括号会被 vue-i18n 消息编译器当作插值占位符解析
// 导致渲染时抛 SyntaxError，因此不走 i18n。
const IMPORT_JSON_PLACEHOLDER = '{"user-agent": "my-client/1.0", "x-relay-token": "..."}'

const showImportPanel = ref(false)
const importPanelId = useId()
const importTriggerRef = ref<HTMLButtonElement | null>(null)
const importText = ref('')
const importPanelRef = ref<HTMLElement | null>(null)
const importTextareaRef = ref<HTMLTextAreaElement | null>(null)

const hasNamedRows = computed(() => props.rows.some((row) => row.name.trim()))

// 面板在弹窗滚动容器（.modal-body）内向下展开，可能落在当前视野之外，
// 打开后必须主动滚入视野，否则看起来像点击无效。
const toggleImportPanel = async () => {
  showImportPanel.value = !showImportPanel.value
  if (!showImportPanel.value) return
  await nextTick()
  importPanelRef.value?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  importTextareaRef.value?.focus({ preventScroll: true })
}

const closeImportPanel = () => {
  showImportPanel.value = false
  importText.value = ''
  importTriggerRef.value?.focus()
}

const applyImport = () => {
  const rows = parseHeaderOverridesJson(importText.value)
  if (rows === null) {
    appStore.showError(t('admin.accounts.headerOverride.importJsonInvalid'))
    return
  }
  emit('update:rows', rows)
  closeImportPanel()
}

const copyAsJson = () => {
  void copyToClipboard(serializeHeaderOverrideRows(props.rows))
}
</script>
