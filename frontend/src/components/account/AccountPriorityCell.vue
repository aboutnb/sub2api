<template>
  <div
    class="inline-flex items-stretch rounded-lg"
    :class="[
      editing || dirty
        ? 'bg-brand-soft'
        : 'bg-transparent'
    ]"
    data-testid="account-priority-cell"
  >
    <button
      type="button"
      class="btn btn-ghost btn-inline btn-icon"
      :disabled="saving || draft <= MIN_PRIORITY"
      :title="t('admin.accounts.priorityQuick.raise')"
      :aria-label="t('admin.accounts.priorityQuick.raise')"
      data-testid="account-priority-decrement"
      @click="step(-1)"
    >
      <svg class="h-3 w-3" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round">
        <path d="M2.5 6h7" />
      </svg>
    </button>

    <input
      v-if="editing"
      ref="inputRef"
      v-model="inputValue"
      type="text"
      inputmode="numeric"
      class="w-10 min-w-0 border-0 bg-transparent p-0 text-center font-mono text-sm tabular-nums text-ink focus:outline-none focus:ring-2 focus:ring-primary-500"
      :aria-label="t('admin.accounts.columns.priority')"
      data-testid="account-priority-input"
      @keydown.enter.prevent="commitInput"
      @keydown.esc.prevent="cancelInput"
      @keydown.up.prevent="nudgeInput(1)"
      @keydown.down.prevent="nudgeInput(-1)"
      @blur="commitInput"
    />
    <button
      v-else
      type="button"
      class="btn btn-ghost btn-inline relative font-mono tabular-nums"
      :class="{ 'text-brand': dirty }"
      :disabled="saving"
      :title="t('admin.accounts.priorityQuick.editHint')"
      data-testid="account-priority-value"
      @click="startEditing"
    >
      {{ draft }}
      <span
        v-if="saving"
        class="absolute -right-0.5 top-1 h-1.5 w-1.5 animate-pulse rounded-full bg-primary-500"
        data-testid="account-priority-saving"
      />
    </button>

    <button
      type="button"
      class="btn btn-ghost btn-inline btn-icon"
      :disabled="saving || draft >= MAX_PRIORITY"
      :title="t('admin.accounts.priorityQuick.lower')"
      :aria-label="t('admin.accounts.priorityQuick.lower')"
      data-testid="account-priority-increment"
      @click="step(1)"
    >
      <svg class="h-3 w-3" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round">
        <path d="M2.5 6h7M6 2.5v7" />
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { update as updateAccount } from '@/api/admin/accounts'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { Account } from '@/types'

const MIN_PRIORITY = 1
const MAX_PRIORITY = 9999
// 连续点击时合并为一次保存，避免每次 +/- 都打一次接口
const SAVE_DEBOUNCE_MS = 450

const props = defineProps<{ account: Account }>()
const emit = defineEmits<{
  (e: 'updated', account: Account): void
  (e: 'error', message: string): void
}>()

const { t } = useI18n()

const draft = ref(props.account.priority)
const saving = ref(false)
const editing = ref(false)
const inputValue = ref('')
const inputRef = ref<HTMLInputElement | null>(null)
let saveTimer: ReturnType<typeof setTimeout> | null = null

const dirty = computed(() => draft.value !== props.account.priority)

watch(
  () => props.account.priority,
  (next) => {
    if (!saving.value && !saveTimer && !editing.value) draft.value = next
  }
)

const clamp = (value: number) => Math.min(MAX_PRIORITY, Math.max(MIN_PRIORITY, Math.round(value)))

const clearTimer = () => {
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
}

const save = async () => {
  clearTimer()
  const target = draft.value
  if (target === props.account.priority) return
  saving.value = true
  try {
    const updated = await updateAccount(props.account.id, { priority: target })
    emit('updated', updated)
  } catch (error) {
    draft.value = props.account.priority
    emit('error', extractApiErrorMessage(error, t('admin.accounts.priorityQuick.failed')))
  } finally {
    saving.value = false
  }
}

const scheduleSave = () => {
  clearTimer()
  saveTimer = setTimeout(() => void save(), SAVE_DEBOUNCE_MS)
}

const step = (delta: number) => {
  if (saving.value) return
  const next = clamp(draft.value + delta)
  if (next === draft.value) return
  draft.value = next
  scheduleSave()
}

const startEditing = async () => {
  if (saving.value) return
  clearTimer()
  inputValue.value = String(draft.value)
  editing.value = true
  await nextTick()
  inputRef.value?.focus()
  inputRef.value?.select()
}

const nudgeInput = (delta: number) => {
  const current = Number.parseInt(inputValue.value, 10)
  inputValue.value = String(clamp((Number.isFinite(current) ? current : draft.value) + delta))
}

const commitInput = () => {
  if (!editing.value) return
  editing.value = false
  const parsed = Number.parseInt(inputValue.value.trim(), 10)
  if (Number.isFinite(parsed)) draft.value = clamp(parsed)
  void save()
}

const cancelInput = () => {
  editing.value = false
  if (!saving.value) draft.value = props.account.priority
}

onBeforeUnmount(() => {
  // 卸载前把还没发出的改动落库，避免翻页/刷新时丢失
  if (saveTimer) void save()
})
</script>
