<template>
  <div>
    <div class="input-label">
      {{ t('admin.users.groups') }}
      <span class="font-normal text-ink-muted">{{ t('common.selectedCount', { count: modelValue.length }) }}</span>
    </div>
    <div
      v-if="isSearchable"
      class="mb-2 flex min-h-11 items-center gap-2 border-b border-line px-2 py-2 focus-within:border-primary-500"
    >
      <Icon name="search" size="sm" class="shrink-0 text-ink-muted" />
      <input
        v-model="searchText"
        type="text"
        :placeholder="t('common.searchPlaceholder')"
        :aria-label="t('common.searchPlaceholder')"
        class="min-w-0 flex-1 bg-transparent text-sm text-ink-strong placeholder:text-ink-muted focus:outline-none dark:text-gray-100 dark:placeholder:text-ink-muted"
      />
    </div>
    <div
      class="grid max-h-48 grid-cols-1 gap-1 overflow-y-auto sm:grid-cols-2"
      role="group"
      :aria-label="t('admin.users.groups')"
    >
      <label
        v-for="group in filteredGroups"
        :key="group.id"
        class="flex min-h-11 cursor-pointer items-center gap-2 rounded-lg px-2 py-2 transition-colors hover:bg-surface-muted"
        :class="
          modelValue.includes(group.id)
            ? 'bg-primary-50 dark:bg-primary-900/20'
            : ''
        "
        :title="group.rate_multiplier == null ? group.name : t('admin.groups.rateAndAccounts', { rate: group.rate_multiplier, count: group.account_count || 0 })"
      >
        <input
          type="checkbox"
          :value="group.id"
          :checked="modelValue.includes(group.id)"
          @change="handleChange(group.id, ($event.target as HTMLInputElement).checked)"
          class="h-4 w-4 shrink-0 rounded border-line-strong text-primary-500 focus:ring-primary-500 dark:border-line-strong"
        />
        <GroupBadge
          :name="group.name"
          :platform="group.platform"
          :subscription-type="group.subscription_type || undefined"
          :rate-multiplier="group.rate_multiplier == null ? undefined : group.rate_multiplier"
          class="min-w-0 flex-1"
        />
        <span class="shrink-0 text-xs text-ink-muted">{{ group.account_count || 0 }}</span>
      </label>
      <div
        v-if="filteredGroups.length === 0"
        class="col-span-full py-4 text-center text-sm text-ink-muted"
      >
        {{ t('common.noGroupsAvailable') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupBadge from './GroupBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import type { Group, GroupPlatform } from '@/types'
import { useAuthStore } from '@/stores'

const { t } = useI18n()
const authStore = useAuthStore()

interface Props {
  modelValue: number[]
  groups: (Group & { account_count?: number })[]
  platform?: GroupPlatform // Optional platform filter
  platforms?: GroupPlatform[] // Optional multi-platform filter (keeps groups compatible with all)
  mixedScheduling?: boolean // For antigravity accounts: allow anthropic/gemini groups
  searchable?: boolean | 'auto'
}

const props = withDefaults(defineProps<Props>(), {
  searchable: 'auto'
})
const emit = defineEmits<{
  'update:modelValue': [value: number[]]
}>()

const searchText = ref('')

const isSearchable = computed(() => {
  if (props.searchable === 'auto') return props.groups.length > 5
  return props.searchable
})

const effectivePlatforms = computed<GroupPlatform[]>(() => {
  if (props.platforms && props.platforms.length > 0) {
    const normalized = Array.from(new Set(props.platforms.filter(Boolean)))
    if (normalized.length > 0) return normalized
  }
  return props.platform ? [props.platform] : []
})

// Filter groups by mode and platform compatibility
const compatibleGroups = computed(() => {
  let result = authStore.isSimpleMode
    ? props.groups.filter((g) => g.platform !== 'composite')
    : props.groups
  if (effectivePlatforms.value.length === 1) {
    const targetPlatform = effectivePlatforms.value[0]
    // antigravity 账户启用混合调度后，可选择 anthropic/gemini 分组
    if (targetPlatform === 'antigravity' && props.mixedScheduling) {
      result = result.filter(
        (g) => g.platform === 'antigravity' || g.platform === 'anthropic' || g.platform === 'gemini' || g.platform === 'composite'
      )
    } else {
      // 默认：只能选择同 platform 的分组；composite 分组可接收任意具体平台账号
      result = result.filter((g) => g.platform === targetPlatform || g.platform === 'composite')
    }
  } else if (effectivePlatforms.value.length > 1) {
    result = result.filter((g) => g.platform === 'composite')
  }
  return result
})

const filteredGroups = computed(() => {
  let result = compatibleGroups.value
  if (isSearchable.value && searchText.value) {
    const q = searchText.value.toLowerCase()
    result = result.filter(
      (g) => g.name.toLowerCase().includes(q) || g.description?.toLowerCase().includes(q)
    )
  }
  return result
})

watch(
  () => [authStore.isSimpleMode, compatibleGroups.value, props.modelValue] as const,
  () => {
    const shouldPrune = authStore.isSimpleMode || effectivePlatforms.value.length > 0
    if (!shouldPrune || props.groups.length === 0) return
    const knownIDs = new Set(props.groups.map((group) => group.id))
    const visibleIDs = new Set(compatibleGroups.value.map((group) => group.id))
    const cleaned = props.modelValue.filter((id) => (
      authStore.isSimpleMode ? visibleIDs.has(id) : !knownIDs.has(id) || visibleIDs.has(id)
    ))
    if (cleaned.length !== props.modelValue.length) emit('update:modelValue', cleaned)
  },
  { immediate: true, deep: true }
)

const handleChange = (groupId: number, checked: boolean) => {
  const newValue = checked
    ? [...props.modelValue, groupId]
    : props.modelValue.filter((id) => id !== groupId)
  emit('update:modelValue', newValue)
}
</script>
