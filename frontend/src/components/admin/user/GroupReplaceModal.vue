<template>
  <BaseDialog :show="show" :title="t('admin.users.replaceGroupTitle')" width="narrow" @close="$emit('close')">
    <div v-if="oldGroup" class="space-y-4">
      <!-- 提示信息 -->
      <p class="text-sm text-ink dark:text-ink-muted">
        {{ t('admin.users.replaceGroupHint', { old: oldGroup.name }) }}
      </p>

      <!-- 当前分组 -->
      <div class="border-y border-line py-3">
        <div class="grid grid-cols-[1rem_minmax(0,1fr)_1rem_minmax(0,1fr)] items-center gap-2">
          <Icon name="shield" size="sm" class="text-primary-600 dark:text-primary-400" />
          <span class="break-words font-medium text-ink-strong">{{ oldGroup.name }}</span>
          <Icon name="arrowRight" size="sm" class="text-ink-muted" />
          <span v-if="selectedGroupId" class="break-words font-medium text-primary-600 dark:text-primary-400">
            {{ availableGroups.find(g => g.id === selectedGroupId)?.name }}
          </span>
          <span v-else class="text-sm text-ink-muted">?</span>
        </div>
      </div>

      <!-- 可选分组列表 -->
      <div v-if="availableGroups.length > 0" class="max-h-64 space-y-1 overflow-y-auto p-1" role="radiogroup" :aria-label="t('admin.users.replaceGroupTitle')">
        <label
          v-for="group in availableGroups"
          :key="group.id"
          class="flex min-h-11 cursor-pointer items-center gap-3 rounded-lg px-3 py-2 transition-colors focus-within:outline focus-within:outline-2 focus-within:outline-primary-500"
          :class="selectedGroupId === group.id
            ? 'bg-primary-50 dark:bg-primary-900/20'
            : 'hover:bg-surface-muted'"
        >
          <input
            type="radio"
            :value="group.id"
            v-model="selectedGroupId"
            name="replacement-group"
            class="h-4 w-4 shrink-0 accent-primary-600"
          />
          <div class="min-w-0 flex-1">
            <span class="block break-words font-medium text-ink-strong">{{ group.name }}</span>
            <span class="text-xs text-ink-muted">{{ group.platform }}</span>
          </div>
        </label>
      </div>

      <!-- 无可选分组 -->
      <div v-else class="py-6 text-center text-sm text-ink-muted">
        {{ t('admin.users.noOtherGroups') }}
      </div>
    </div>

    <template #footer>
      <div class="flex flex-wrap justify-end gap-3">
        <button type="button" @click="$emit('close')" class="btn btn-ghost">{{ t('common.cancel') }}</button>
        <button
          type="button"
          @click="handleReplace"
          :disabled="!selectedGroupId || submitting"
          :aria-busy="submitting"
          class="btn btn-primary"
        >
          <svg v-if="submitting" class="-ml-1 mr-2 h-4 w-4 animate-spin motion-reduce:animate-none" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ submitting ? t('common.saving') : t('admin.users.replaceGroupConfirm') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { AdminUser, AdminGroup } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'

interface Props {
  show: boolean
  user: AdminUser | null
  oldGroup: { id: number; name: string } | null
  allGroups: AdminGroup[]
}

const props = defineProps<Props>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n()
const appStore = useAppStore()

const selectedGroupId = ref<number | null>(null)
const submitting = ref(false)

// 可选的专属标准分组（排除当前 oldGroup）
const availableGroups = computed(() => {
  if (!props.oldGroup) return []
  return props.allGroups.filter(
    g => g.status === 'active' && g.is_exclusive && g.subscription_type === 'standard' && g.id !== props.oldGroup!.id
  )
})

watch(() => props.show, (v) => {
  if (v) {
    selectedGroupId.value = null
  }
})

const handleReplace = async () => {
  if (!props.user || !props.oldGroup || !selectedGroupId.value) return
  submitting.value = true

  try {
    const result = await adminAPI.users.replaceGroup(props.user.id, props.oldGroup.id, selectedGroupId.value)
    appStore.showSuccess(t('admin.users.replaceGroupSuccess', { count: result.migrated_keys }))
    emit('success')
    emit('close')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
    console.error('Failed to replace group:', error)
  } finally {
    submitting.value = false
  }
}
</script>
