<template>
  <div v-if="totalResults > 0 || selectedIds.length > 0" class="account-bulk-actions mb-4 border-b border-line py-3" :class="selectedIds.length ? 'space-y-2' : 'flex flex-wrap items-center justify-between gap-2'">
    <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
      <span v-if="allResultsSelected" class="text-sm font-medium text-primary-900 dark:text-primary-100">
        {{ t('admin.accounts.bulkActions.selectedAll', { count: selectedIds.length }) }}
      </span>
      <span v-else-if="selectedIds.length > 0" class="text-sm font-medium text-primary-900 dark:text-primary-100">
        {{ t('admin.accounts.bulkActions.selected', { count: selectedIds.length }) }}
      </span>
      <span v-else class="text-sm font-medium text-primary-900 dark:text-primary-100">
        {{ t('admin.accounts.bulkEdit.title') }}
      </span>
      <template v-if="selectedIds.length > 0">
        <button
          type="button"
          @click="$emit('select-page')"
          class="btn btn-ghost btn-sm"
        >
          {{ t('admin.accounts.bulkActions.selectCurrentPage') }}
        </button>
      </template>
      <template v-if="!allResultsSelected && totalResults > selectedIds.length">
        <button
          type="button"
          :disabled="selectingAll"
          @click="$emit('select-all-results')"
          class="btn btn-ghost btn-sm"
        >
          {{
            selectingAll
              ? t('admin.accounts.bulkActions.selectingAll')
              : t('admin.accounts.bulkActions.selectAllResults', { count: totalResults })
          }}
        </button>
      </template>
      <template v-if="selectedIds.length > 0">
        <button
          type="button"
          @click="$emit('clear')"
          class="btn btn-ghost btn-sm"
        >
          {{ t('admin.accounts.bulkActions.clear') }}
        </button>
      </template>
    </div>
    <div class="flex min-w-0 flex-wrap items-center gap-2">
      <template v-if="selectedIds.length > 0">
        <button type="button" @click="$emit('edit-selected')" class="btn btn-primary btn-sm">{{ t('admin.accounts.bulkActions.edit') }}</button>
        <button type="button" @click="$emit('reset-status')" class="btn btn-ghost btn-sm">{{ t('admin.accounts.bulkActions.resetStatus') }}</button>
        <button type="button" @click="$emit('refresh-token')" class="btn btn-ghost btn-sm">{{ t('admin.accounts.bulkActions.refreshToken') }}</button>
        <button type="button" @click="$emit('probe-upstream-billing')" class="btn btn-ghost btn-sm">{{ t('admin.accounts.bulkActions.probeUpstreamBilling') }}</button>
        <button type="button" @click="$emit('toggle-schedulable', true)" class="btn btn-ghost btn-sm">{{ t('admin.accounts.bulkActions.enableScheduling') }}</button>
        <button type="button" @click="$emit('toggle-schedulable', false)" class="btn btn-ghost btn-sm text-amber-700 dark:text-amber-300">{{ t('admin.accounts.bulkActions.disableScheduling') }}</button>
        <button type="button" @click="$emit('batch-test')" class="btn btn-ghost btn-sm">{{ t('admin.accounts.bulkActions.batchTest') }}</button>
        <button type="button" @click="$emit('delete')" class="btn btn-ghost text-danger">{{ t('admin.accounts.bulkActions.delete') }}</button>
      </template>
      <button v-if="totalResults > 0" type="button" @click="$emit('edit-filtered')" class="btn btn-sm" :class="selectedIds.length ? 'btn-ghost' : 'btn-primary'">
        {{ t('admin.accounts.bulkEdit.submit') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  selectedIds: number[]
  totalResults: number
  selectingAll: boolean
  allResultsSelected: boolean
}>()

defineEmits([
  'delete',
  'edit-selected',
  'edit-filtered',
  'clear',
  'select-page',
  'select-all-results',
  'toggle-schedulable',
  'reset-status',
  'refresh-token',
  'batch-test',
  'probe-upstream-billing'
])

const { t } = useI18n()
</script>

<style scoped>
.account-bulk-actions .btn {
  max-width: 100%;
  white-space: normal;
  overflow-wrap: anywhere;
}
</style>
