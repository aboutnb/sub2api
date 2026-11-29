<template>
  <div v-if="entry.status === 'idle'" class="shrink-0">
    <button
      type="button"
      class="btn btn-ghost"
      @click="handleFetch"
    >
      {{ t('usage.ipGeo.fetch') }}
    </button>
  </div>

  <div
    v-else-if="entry.status === 'loading'"
    class="flex min-h-[var(--av-button-height)] shrink-0 items-center gap-2 text-sm text-ink-muted"
    role="status"
  >
    <svg class="h-3 w-3 animate-spin" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path
        stroke-linecap="round"
        stroke-linejoin="round"
        stroke-width="2"
        d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
      />
    </svg>
    {{ t('usage.ipGeo.fetching') }}
  </div>

  <div v-else-if="entry.status === 'success'" class="flex shrink-0 items-center gap-1">
    <button
      type="button"
      class="btn btn-ghost"
      :title="tooltipText"
      @click="handleOpenDetail"
    >
      <span class="max-w-40 truncate">{{ entry.label }}</span>
    </button>
    <button
      type="button"
      class="btn btn-ghost btn-icon"
      :title="t('usage.ipGeo.refreshTitle')"
      :aria-label="t('usage.ipGeo.refreshTitle')"
      @click="handleRefresh"
    >
      <Icon name="refresh" size="xs" />
    </button>
  </div>

  <div v-else-if="entry.status === 'error'" class="shrink-0">
    <button
      type="button"
      class="btn btn-ghost text-danger"
      @click="handleFetch"
    >
      {{ t('usage.ipGeo.failed') }}
    </button>
  </div>

  <div v-else class="flex min-h-[var(--av-button-height)] shrink-0 items-center text-sm text-ink-muted">
    {{ t('usage.ipGeo.private') }}
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { fetchOne, getEntry } from '@/utils/ipGeoLookup'

const props = defineProps<{ ip: string }>()
const { t } = useI18n()

const entry = computed(() => getEntry(props.ip))

const tooltipText = computed(() => {
  const detail = entry.value.detail
  if (!detail) return ''
  const lines = [
    detail.organization ? `${t('usage.ipGeo.detailOrg')}: ${detail.organization}` : '',
    detail.timezone ? `${t('usage.ipGeo.detailTimezone')}: ${detail.timezone}` : '',
    detail.accuracy != null ? `${t('usage.ipGeo.detailAccuracy')}: ${detail.accuracy}km` : '',
    detail.latitude && detail.longitude
      ? `${t('usage.ipGeo.detailCoordinates')}: ${detail.latitude}, ${detail.longitude}`
      : '',
  ].filter(Boolean)
  return lines.join('\n')
})

const handleFetch = () => {
  void fetchOne(props.ip)
}

const handleRefresh = () => {
  void fetchOne(props.ip, true)
}

const handleOpenDetail = () => {
  window.open(
    `https://www.iplocation.net/ip-lookup?query=${encodeURIComponent(props.ip)}`,
    '_blank',
    'noopener,noreferrer'
  )
}
</script>
