<template>
  <button
    v-if="visible"
    type="button"
    data-testid="new-feature-badge"
    :aria-label="t('common.dismissNewFeature')"
    :title="t('common.dismissNewFeature')"
    :class="[
      'btn btn-ghost shrink-0',
      compact ? 'btn-icon align-middle' : '',
    ]"
    @click.stop.prevent="dismiss"
  >
    <span v-if="compact" aria-hidden="true" class="h-2 w-2 shrink-0 rounded-full bg-amber-500 dark:bg-amber-400"></span>
    <span v-else>{{ t('common.newFeature') }}</span>
  </button>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNewFeatureNoticeStore } from '@/stores/newFeatureNotices'

const props = withDefaults(defineProps<{
  noticeId: string
  userId: number | null | undefined
  compact?: boolean
}>(), {
  compact: false,
})

const { t } = useI18n()
const notices = useNewFeatureNoticeStore()
watch(() => props.userId, (userId) => notices.loadUser(userId), { immediate: true })
const visible = computed(() => props.userId != null && !notices.isDismissed(props.userId, props.noticeId))

function dismiss(): void {
  notices.dismiss(props.userId, props.noticeId)
}
</script>
