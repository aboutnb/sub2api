<template>
  <div class="plaza-filters space-y-4">
    <div class="plaza-search-row query-controls">
      <div class="relative min-w-0">
        <label :for="searchId" class="sr-only">{{ t('modelPlaza.filters.modelLabel') }}</label>
        <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-ink-muted" />
        <input :id="searchId" :value="search" type="text" :placeholder="t('modelPlaza.filters.searchPlaceholder')" class="input pl-9 pr-11" @input="$emit('update:search', ($event.target as HTMLInputElement).value)" />
        <button v-if="search" type="button" :aria-label="t('common.clear')" class="btn btn-ghost btn-icon absolute right-0 top-1/2 -translate-y-1/2" @click="$emit('update:search', '')"><Icon name="x" size="xs" /></button>
      </div>
      <Select :model-value="groupId" :options="groupOptions" :aria-label="t('modelPlaza.filters.groupLabel')" @update:model-value="$emit('update:groupId', $event === 'all' ? 'all' : Number($event))" />
      <Select :model-value="rate" :options="rateOptions" :aria-label="t('modelPlaza.filters.rateLabel')" @update:model-value="$emit('update:rate', $event === 'all' ? 'all' : Number($event))" />
    </div>
    <div class="plaza-platforms" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
      <button v-for="p in ['all', ...platforms]" :key="p" type="button" :aria-pressed="platform === p" :disabled="p !== 'all' && !platformEnabled(p)" @click="$emit('update:platform', p)">
        <PlatformIcon v-if="p !== 'all'" :platform="p as GroupPlatform" size="xs" />
        {{ p === 'all' ? t('modelPlaza.filters.all') : p }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  /** 数据中出现的平台(去重排序后)。 */
  platforms: string[]
  /** 全量分组(含平台与生效倍率),三个维度的置灰联动由此推导。 */
  groups: Array<{ id: number; name: string; platform: string; rate: number }>
  /** 全量生效倍率去重升序。 */
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  /** 模型名搜索词(纯前端过滤)。 */
  search: string
}>()

defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
}>()

const { t } = useI18n()
const searchId = useId()

/**
 * 三个维度互为约束(faceted):某选项可点 ⟺ 在「其他两维」当前选择下仍有分组命中。
 * 「全部」永远可点,作为解除本维约束的出口;可点项组合恒有结果,无需选择修正。
 */
function platformEnabled(p: string): boolean {
  return props.groups.some(
    (g) =>
      g.platform === p &&
      (props.groupId === 'all' || g.id === props.groupId) &&
      (props.rate === 'all' || g.rate === props.rate)
  )
}

function groupEnabled(g: { platform: string; rate: number }): boolean {
  return (
    (props.platform === 'all' || g.platform === props.platform) &&
    (props.rate === 'all' || g.rate === props.rate)
  )
}

function rateEnabled(r: number): boolean {
  return props.groups.some(
    (g) =>
      g.rate === r &&
      (props.platform === 'all' || g.platform === props.platform) &&
      (props.groupId === 'all' || g.id === props.groupId)
  )
}


const groupOptions = computed(() => [
  { value: 'all', label: t('modelPlaza.filters.groupLabel') + ' · ' + t('modelPlaza.filters.all') },
  ...props.groups.map(g => ({ value: g.id, label: g.name, disabled: !groupEnabled(g) }))
])
const rateOptions = computed(() => [
  { value: 'all', label: t('modelPlaza.filters.rateLabel') + ' · ' + t('modelPlaza.filters.all') },
  ...props.rates.map(r => ({ value: r, label: r + 'x', disabled: !rateEnabled(r) }))
])
</script>

<style scoped>
.plaza-search-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(180px, 220px) minmax(120px, 150px); gap: 16px; }
.plaza-platforms { display: flex; gap: 20px; overflow-x: auto; border-bottom: 1px solid var(--av-color-border-default); }
.plaza-platforms button { display: inline-flex; align-items: center; gap: 8px; flex-shrink: 0; min-height: 44px; padding: 8px 4px; border-bottom: 2px solid transparent; font-size: 14px; color: var(--av-color-text-muted); }
.plaza-platforms button[aria-pressed='true'] { color: var(--av-color-brand-primary); border-bottom-color: currentColor; }
.plaza-platforms button:hover:not(:disabled) { color: var(--av-color-brand-primary); }
.plaza-platforms button:disabled { opacity: .4; cursor: not-allowed; }
.plaza-platforms button:focus-visible { outline: 2px solid var(--av-color-focus-ring); outline-offset: -2px; }
@media(max-width: 640px) { .plaza-search-row { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 12px; } .plaza-search-row > :first-child { grid-column: 1 / -1; } }
</style>
