<template>
  <div class="space-y-2 border-t border-ink-200 pt-4 dark:border-ink-700">
    <div class="grid gap-3 sm:grid-cols-2">
      <label class="text-sm font-medium text-ink">
        {{ t('admin.groups.form.refusalBilling') }}
        <select v-model="mode" class="input mt-1 w-full">
          <option value="free">{{ t('admin.groups.form.refusalFree') }}</option>
          <option value="usage">{{ t('admin.groups.form.refusalUsage') }}</option>
          <option value="fixed">{{ t('admin.groups.form.refusalFixed') }}</option>
        </select>
      </label>
      <label v-if="mode === 'fixed'" class="text-sm font-medium text-ink">
        {{ t('admin.groups.form.refusalPrice') }}
        <input v-model.number="price" class="input mt-1 w-full" type="number" min="0.00000001" step="0.00000001" required />
      </label>
    </div>
    <p class="text-xs text-ink-muted">{{ t('admin.groups.form.refusalHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const mode = defineModel<'free' | 'usage' | 'fixed'>('mode', { required: true })
const price = defineModel<number>('price', { required: true })
</script>
