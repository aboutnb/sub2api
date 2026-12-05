<template>
  <div class="plaza-filters">
    <div class="plaza-filter-controls">
      <div class="relative min-w-0 max-sm:col-span-2">
        <Icon name="search" size="md" class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-ink-muted" />
        <input
          :value="search" type="search"
          :aria-label="t('modelPlaza.filters.searchPlaceholder')"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          class="input plaza-search pl-11 pr-11"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
        />
        <button v-if="search" type="button" :aria-label="t('common.clear')"
          class="plaza-clear absolute right-0 top-0 flex h-12 w-11 items-center justify-center rounded-xl text-ink-muted hover:text-primary-600"
          @click="$emit('update:search', '')">
          <Icon name="x" size="sm" />
        </button>
      </div>
      <Select :model-value="groupId" :options="groupOptions"
        :aria-label="t('modelPlaza.filters.groupLabel')" class="plaza-filter-select min-w-0"
        @update:model-value="$emit('update:groupId', $event as number | 'all')" />
      <Select :model-value="rate" :options="rateOptions"
        :aria-label="t('modelPlaza.filters.rateLabel')" class="plaza-filter-select min-w-0"
        @update:model-value="$emit('update:rate', $event as number | 'all')" />
    </div>
    <div class="plaza-platforms" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
      <button v-for="p in ['all', ...platforms]" :key="p" type="button"
        class="plaza-platform" :aria-pressed="platform === p"
        :disabled="p !== 'all' && !platformEnabled(p)" @click="$emit('update:platform', p)">
        <PlatformIcon v-if="p !== 'all'" :platform="p as GroupPlatform" size="sm" :style="{ color: platformAccentColor(p) }" />
        {{ p === 'all' ? t('modelPlaza.filters.all') : p }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Select from '@/components/common/Select.vue'
import { platformAccentColor } from '@/utils/platformColors'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  platforms: string[]
  groups: Array<{ id: number; name: string; platform: string; rate: number }>
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  search: string
}>()
defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
}>()
const { t } = useI18n()

// Other facets remain constraints; "all" always provides a way to reset.
function platformEnabled(p: string): boolean {
  return props.groups.some(g => g.platform === p &&
    (props.groupId === 'all' || g.id === props.groupId) &&
    (props.rate === 'all' || g.rate === props.rate))
}
const groupOptions = computed(() => [
  { value: 'all', label: t('modelPlaza.filters.groupLabel') + ' · ' + t('modelPlaza.filters.all') },
  ...props.groups.map(g => ({ value: g.id, label: g.name, disabled:
    (props.platform !== 'all' && g.platform !== props.platform) ||
    (props.rate !== 'all' && g.rate !== props.rate) }))
])
const rateOptions = computed(() => [
  { value: 'all', label: t('modelPlaza.filters.rateLabel') + ' · ' + t('modelPlaza.filters.all') },
  ...props.rates.map(r => ({ value: r, label: r + 'x', disabled: !props.groups.some(g =>
    g.rate === r && (props.platform === 'all' || g.platform === props.platform) &&
    (props.groupId === 'all' || g.id === props.groupId)) }))
])
</script>

<style scoped>
.plaza-filter-controls {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(150px, 220px) minmax(120px, 160px);
  gap: 12px;
}
.plaza-search.input,
.plaza-filter-select :deep(.select-trigger) {
  height: 48px;
  border: 1px solid var(--av-color-border-default);
  border-radius: 12px;
  background: var(--av-color-bg-surface);
  box-shadow: none;
  font-size: 14px;
}
.plaza-search::-webkit-search-cancel-button { display: none; }
.plaza-platforms {
  display: flex;
  flex-wrap: wrap;
  gap: 0 12px;
  margin-top: 18px;
  border-bottom: 1px solid var(--av-color-border-default);
}
.plaza-platform {
  display: inline-flex;
  min-height: 48px;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 2px solid transparent;
  color: var(--av-color-text-muted);
  font-size: 14px;
  transition: color .15s, background-color .15s;
}
.plaza-platform:hover:not(:disabled) { background: var(--av-color-brand-primary-soft); }
.plaza-platform[aria-pressed='true'] { border-bottom-color: var(--av-color-brand-primary); color: var(--av-color-brand-primary); font-weight: 600; }
.plaza-platform:disabled { opacity: .4; cursor: not-allowed; }
.plaza-platform:focus-visible, .plaza-clear:focus-visible { outline: 2px solid var(--av-color-brand-primary); outline-offset: -2px; }
@media (max-width: 639px) {
  .plaza-filter-controls { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .plaza-platforms { gap: 0 4px; margin-top: 12px; }
  .plaza-platform { padding-inline: 10px; }
}
</style>
